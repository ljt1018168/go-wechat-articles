type Claims struct {
	TenantID string `json:"tid"`
	UserID   string `json:"uid"`
	Role     string `json:"role"`
	Scope    string `json:"scope"`
	Ver      int    `json:"ver"` // 权限版本号，改密码/改角色/禁用时 +1
	jwt.RegisteredClaims
}
