package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// A page's or database page's lock for me takes {unlocked} as its state for
// the person asking, or {locked}, as the lock itself names it (PUT
// /database-rows/{rowId}/lock), meaning the other way round: locked true
// locks it for them again (2026-11-16: an agent sent {locked: true} as the
// row's lock takes it and was refused). Both, at odds, are refused. Locking
// it again may name the unlock it ends by when it was made (unlockedAt, as
// a read of the lock says it), leaving one made since (page_unlock_for_me.go).
type pageLockForMeState struct {
	Unlocked   *bool  `json:"unlocked"`
	Locked     *bool  `json:"locked"`
	UnlockedAt *int64 `json:"unlockedAt"`
}

// pageLockForMeRefusal names the fields a lock for me takes.
const pageLockForMeRefusal = "Give unlocked: true to unlock the locked page for you, or false (or locked: true) to lock it for you again."

// bindPageLockForMe reads whether the request unlocks the page for its
// person, and which unlock locking it again ends; ok is false when the body
// says neither, or both at odds.
func bindPageLockForMe(event *core.RequestEvent) (pageLockForMeChange, bool) {
	input := pageLockForMeState{}
	if event.BindBody(&input) != nil {
		return pageLockForMeChange{}, false
	}
	change, ok := pageLockForMeChange{}, true
	switch {
	case input.Unlocked != nil && input.Locked != nil:
		change.Unlocked, ok = *input.Unlocked, *input.Unlocked != *input.Locked
	case input.Unlocked != nil:
		change.Unlocked = *input.Unlocked
	case input.Locked != nil:
		change.Unlocked = !*input.Locked
	default:
		return pageLockForMeChange{}, false
	}
	if !change.Unlocked && input.UnlockedAt != nil && *input.UnlockedAt > 0 {
		change.EndsMadeBy = *input.UnlockedAt
	}
	return change, ok
}
