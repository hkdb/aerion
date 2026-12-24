package sync

import (
	"context"
	"fmt"
	"sort"
	gosync "sync"

	"github.com/hkdb/aerion/internal/account"
	"github.com/hkdb/aerion/internal/folder"
)

// Server-side search across folders. IMAP SEARCH is one command per
// mailbox on one connection, so "everywhere" is a bounded fan-out: accounts
// in parallel, a few folders in flight per account, one event per finished
// folder so the UI can fill in progressively, and a deadline on the whole
// run (the caller's ctx). It reuses IMAPSearch for each folder unchanged.

// serverSearchPerAccount caps folders in flight per account. The pool allows
// 4 connections per account and sync/IDLE need the rest.
const serverSearchPerAccount = 2

// ServerSearchScope narrows a server search: empty = every enabled account;
// AccountID = one account; AccountID+FolderID = one folder.
type ServerSearchScope struct {
	AccountID string
	FolderID  string
}

// ServerSearchEvent is emitted once per searched folder and once more with
// Finished set when the run ends (completed, cancelled or timed out).
type ServerSearchEvent struct {
	SearchID    string              `json:"searchId"`
	AccountID   string              `json:"accountId,omitempty"`
	AccountName string              `json:"accountName,omitempty"`
	FolderID    string              `json:"folderId,omitempty"`
	FolderName  string              `json:"folderName,omitempty"`
	Results     []*IMAPSearchResult `json:"results,omitempty"`
	TotalCount  int                 `json:"totalCount"`
	Error       string              `json:"error,omitempty"`
	Done        int                 `json:"done"`
	Total       int                 `json:"total"`
	Finished    bool                `json:"finished"`
}

// serverSearchTarget is one folder to search, with its account for display.
type serverSearchTarget struct {
	account *account.Account
	folder  *folder.Folder
}

// IMAPSearchAll runs the fan-out described above. perFolderLimit bounds the
// results kept per folder. emit is called from worker goroutines (it must be
// safe to call concurrently) and always receives a final Finished event.
func (e *Engine) IMAPSearchAll(ctx context.Context, searchID string, scope ServerSearchScope, query string, perFolderLimit int, emit func(ServerSearchEvent)) error {
	return e.imapSearchAll(ctx, searchID, scope, query, perFolderLimit, emit, e.IMAPSearch)
}

// folderSearchFunc matches Engine.IMAPSearch; injected for tests.
type folderSearchFunc func(ctx context.Context, accountID, folderID, query string, limit int) (*IMAPSearchResponse, error)

func (e *Engine) imapSearchAll(ctx context.Context, searchID string, scope ServerSearchScope, query string, perFolderLimit int, emit func(ServerSearchEvent), search folderSearchFunc) error {
	targets, err := e.serverSearchTargets(scope)
	if err != nil {
		emit(ServerSearchEvent{SearchID: searchID, Finished: true, Error: err.Error()})
		return err
	}
	total := len(targets)
	if total == 0 {
		emit(ServerSearchEvent{SearchID: searchID, Finished: true})
		return nil
	}

	// Group by account so each account gets its own small worker pool.
	byAccount := map[string][]serverSearchTarget{}
	var order []string
	for _, t := range targets {
		if _, seen := byAccount[t.account.ID]; !seen {
			order = append(order, t.account.ID)
		}
		byAccount[t.account.ID] = append(byAccount[t.account.ID], t)
	}

	var (
		mu   gosync.Mutex
		done int
		wg   gosync.WaitGroup
	)
	report := func(ev ServerSearchEvent) {
		mu.Lock()
		done++
		ev.Done = done
		mu.Unlock()
		ev.SearchID = searchID
		ev.Total = total
		emit(ev)
	}

	for _, accountID := range order {
		accountTargets := byAccount[accountID]
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem := make(chan struct{}, serverSearchPerAccount)
			var inner gosync.WaitGroup
			for _, t := range accountTargets {
				if ctx.Err() != nil {
					report(ServerSearchEvent{AccountID: t.account.ID, AccountName: t.account.Name, FolderID: t.folder.ID, FolderName: t.folder.Name, Error: ctx.Err().Error()})
					continue
				}
				sem <- struct{}{}
				inner.Add(1)
				go func(t serverSearchTarget) {
					defer inner.Done()
					defer func() { <-sem }()
					ev := ServerSearchEvent{AccountID: t.account.ID, AccountName: t.account.Name, FolderID: t.folder.ID, FolderName: t.folder.Name}
					resp, err := search(ctx, t.account.ID, t.folder.ID, query, perFolderLimit)
					switch {
					case err != nil:
						ev.Error = err.Error()
					case resp != nil:
						ev.Results = resp.Results
						ev.TotalCount = resp.TotalCount
					}
					report(ev)
				}(t)
			}
			inner.Wait()
		}()
	}
	wg.Wait()

	emit(ServerSearchEvent{SearchID: searchID, Done: total, Total: total, Finished: true})
	return ctx.Err()
}

// serverSearchTargets resolves the scope to the folders to search. A Gmail
// account (one with an All Mail folder) is searched through All Mail only,
// since every label is a view of it; that turns ~20 searches into one.
func (e *Engine) serverSearchTargets(scope ServerSearchScope) ([]serverSearchTarget, error) {
	var accounts []*account.Account
	switch {
	case scope.AccountID != "":
		acc, err := e.accountStore.Get(scope.AccountID)
		if err != nil {
			return nil, fmt.Errorf("failed to load account: %w", err)
		}
		if acc == nil {
			return nil, fmt.Errorf("account not found: %s", scope.AccountID)
		}
		accounts = []*account.Account{acc}
	default:
		all, err := e.accountStore.List()
		if err != nil {
			return nil, fmt.Errorf("failed to list accounts: %w", err)
		}
		for _, acc := range all {
			if acc.Enabled {
				accounts = append(accounts, acc)
			}
		}
	}

	var targets []serverSearchTarget
	for _, acc := range accounts {
		folders, err := e.folderStore.List(acc.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to list folders for %s: %w", acc.Name, err)
		}
		for _, f := range selectServerSearchFolders(folders, scope.FolderID) {
			targets = append(targets, serverSearchTarget{account: acc, folder: f})
		}
	}
	return targets, nil
}

// selectServerSearchFolders picks the folders of one account to search:
// the scoped folder alone, All Mail alone when the account has one, else
// every folder with the inbox first so the likeliest hits arrive first.
func selectServerSearchFolders(folders []*folder.Folder, folderID string) []*folder.Folder {
	if folderID != "" {
		for _, f := range folders {
			if f.ID == folderID {
				return []*folder.Folder{f}
			}
		}
		return nil
	}
	for _, f := range folders {
		if f.Type == folder.TypeAll {
			return []*folder.Folder{f}
		}
	}
	out := make([]*folder.Folder, 0, len(folders))
	out = append(out, folders...)
	sort.SliceStable(out, func(i, j int) bool {
		return folderRank(out[i].Type) < folderRank(out[j].Type)
	})
	return out
}

func folderRank(t folder.Type) int {
	switch t {
	case folder.TypeInbox:
		return 0
	case folder.TypeArchive, folder.TypeSent, folder.TypeFolder, folder.TypeStarred:
		return 1
	case folder.TypeDrafts:
		return 2
	default: // spam, trash last
		return 3
	}
}
