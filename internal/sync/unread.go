package sync

// mergeUnread folds the local unread-count changes made while a sync was
// running onto the server's STATUS snapshot.
//
// Local actions (mark read, trash, move) adjust folders.unread_count by a
// delta the moment the user acts; their server STORE/EXPUNGE lands later. A
// sync takes STATUS UNSEEN at its start and writes it at its end, so without
// this merge a read or delete that happens mid-sync is overwritten by the
// pre-action server value and the sidebar badge sticks at 1 until the next
// sync. baseUnread is the local count read just before STATUS and
// currentUnread the local count at write time; their difference is exactly
// the local change the snapshot cannot contain.
//
// ok is false when the server value is implausible (unseen > total, the
// "random big number" from STATUS on a selected mailbox) so callers keep
// their local-recount fallback.
func mergeUnread(serverUnseen, total, baseUnread, currentUnread int) (int, bool) {
	if serverUnseen > total {
		return 0, false
	}
	n := serverUnseen + (currentUnread - baseUnread)
	if n < 0 {
		n = 0
	}
	if n > total {
		n = total
	}
	return n, true
}

// unreadNow returns the folder's current local unread count, or fallback when
// the row cannot be read.
func (e *Engine) unreadNow(folderID string, fallback int) int {
	f, err := e.folderStore.Get(folderID)
	if err != nil || f == nil {
		return fallback
	}
	return f.UnreadCount
}
