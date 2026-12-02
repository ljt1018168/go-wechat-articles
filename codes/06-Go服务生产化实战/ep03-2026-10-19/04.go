type Policy struct {
	declared bool // 零值 = 没声明，不是"公开"
	authn    bool
	role     string
	scope    string
	owner    bool
}

func Public() Policy { return Policy{declared: true} }
func Authed() Policy { return Policy{declared: true, authn: true} }

func (s *Server) Validate() error {
	var missing []string
	for _, rt := range s.routes {
		if !s.policy[rt].declared {
			missing = append(missing, rt)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("以下路由没有声明访问策略，拒绝启动: %s", strings.Join(missing, ", "))
	}
	return nil
}
