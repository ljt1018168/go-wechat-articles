// Scope 是「这次操作允许碰哪些租户」的唯一凭证。
// 字段不导出，包外没法用 struct literal 拼出一个可用的 Scope。
type Scope struct {
	tenant tenant.ID
	all    bool
	reason string
}

var ErrNoScope = errors.New("store: 没有有效的租户 Scope，拒绝执行")

func ForTenant(id tenant.ID) (Scope, error) {
	if !id.Valid() {
		return Scope{}, fmt.Errorf("%w (拿到的租户 ID = %q)", ErrNoScope, string(id))
	}
	return Scope{tenant: id}, nil
}

// 跨租户 Scope 必须写理由，理由会跟着查询进日志。
func AllTenants(reason string) (Scope, error) {
	if strings.TrimSpace(reason) == "" {
		return Scope{}, errors.New("store.AllTenants: 必须写明跨租户的理由")
	}
	return Scope{all: true, reason: reason}, nil
}

// 每个数据访问方法的第一个动作。
func (s Scope) check() error {
	if s.all {
		return nil
	}
	if !s.tenant.Valid() {
		return ErrNoScope
	}
	return nil
}
