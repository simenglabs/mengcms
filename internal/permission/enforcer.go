package permission

// Can reports whether the actor may perform action on the content-type. Admin
// bypasses; an unknown content-type in the rules means deny.
func (a *Actor) Can(slug, action string) bool {
	if a.Admin {
		return true
	}
	p, ok := a.Rules[slug]
	if !ok {
		return false
	}
	switch action {
	case ActionCreate:
		return p.Create
	case ActionRead:
		return p.Read
	case ActionUpdate:
		return p.Update
	case ActionDelete:
		return p.Delete
	case ActionPublish:
		return p.Publish
	}
	return false
}

// FilterRead removes fields the actor may not read, in place, before the entry
// is returned (task 5.4).
func (a *Actor) FilterRead(slug string, data map[string]any) {
	if a.Admin {
		return
	}
	for key, fp := range a.Rules[slug].FieldPermissions {
		if fp.Read != nil && !*fp.Read {
			delete(data, key)
		}
	}
}

// StripUnwritable drops fields the actor may not update from a write payload
// (task 5.4: ignore, don't persist).
func (a *Actor) StripUnwritable(slug string, payload map[string]any) {
	if a.Admin {
		return
	}
	for key, fp := range a.Rules[slug].FieldPermissions {
		if fp.Update != nil && !*fp.Update {
			delete(payload, key)
		}
	}
}

// OwnerScoped reports whether this actor sees only its own rows for the
// content-type (row_filter created_by = $currentUser). This drives a WHERE
// clause, never in-memory filtering (aturan #4).
func (a *Actor) OwnerScoped(slug string) bool {
	if a.Admin {
		return false
	}
	return a.Rules[slug].RowFilter["created_by"] == "$currentUser"
}
