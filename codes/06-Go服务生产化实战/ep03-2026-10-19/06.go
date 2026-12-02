if o.Tenant != cl.TenantID || (o.Owner != cl.UserID && cl.Role != "admin") {
	writeErr(w, 404, "not_found", id)
	return
}
