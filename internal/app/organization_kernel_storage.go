package app

// RefusedUnlessStorage is refusedUnlessStorage for the organization module:
// its refusal for a check err stopped, unless the database failed it, which
// goes on as itself — never a refusal of what it never read.
var RefusedUnlessStorage = refusedUnlessStorage
