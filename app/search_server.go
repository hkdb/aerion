package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hkdb/aerion/internal/logging"
	aerionsync "github.com/hkdb/aerion/internal/sync"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Server search from the command launcher: one run at a time, progressive
// results over the "search:server" event, cancellable. See
// internal/sync/search_all.go for the fan-out itself.

const (
	serverSearchDeadline       = 45 * time.Second
	serverSearchPerFolderLimit = 10
)

// serverSearchState tracks the single in-flight run.
type serverSearchState struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	id     string
}

// StartServerSearch cancels any running server search and starts a new one
// over the given scope ("" = everywhere / every folder). It returns the run
// id; the frontend ignores "search:server" events carrying another id.
func (a *App) StartServerSearch(accountID, folderID, query string) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return "", fmt.Errorf("empty query")
	}
	if folderID != "" && accountID == "" {
		return "", fmt.Errorf("folder scope requires an account")
	}

	log := logging.WithComponent("app.search")
	ctx, cancel := context.WithTimeout(a.ctx, serverSearchDeadline)
	id := uuid.New().String()

	a.serverSearch.mu.Lock()
	if a.serverSearch.cancel != nil {
		a.serverSearch.cancel()
	}
	a.serverSearch.cancel = cancel
	a.serverSearch.id = id
	a.serverSearch.mu.Unlock()

	scope := aerionsync.ServerSearchScope{AccountID: accountID, FolderID: folderID}
	log.Info().Str("account", accountID).Str("folder", folderID).Msg("Server search started")

	go func() {
		defer recoverPanic("app.search", "server search")
		defer func() {
			cancel()
			a.serverSearch.mu.Lock()
			if a.serverSearch.id == id {
				a.serverSearch.cancel = nil
				a.serverSearch.id = ""
			}
			a.serverSearch.mu.Unlock()
		}()
		err := a.syncEngine.IMAPSearchAll(ctx, id, scope, query, serverSearchPerFolderLimit, func(ev aerionsync.ServerSearchEvent) {
			wailsRuntime.EventsEmit(a.ctx, "search:server", ev)
		})
		if err != nil && ctx.Err() == nil {
			log.Warn().Err(err).Msg("Server search failed")
		}
	}()

	return id, nil
}

// CancelServerSearch stops the running server search, if any.
func (a *App) CancelServerSearch() {
	a.serverSearch.mu.Lock()
	defer a.serverSearch.mu.Unlock()
	if a.serverSearch.cancel != nil {
		a.serverSearch.cancel()
		a.serverSearch.cancel = nil
		a.serverSearch.id = ""
	}
}
