// 模拟一个"失败时返回 nil + error"的函数
func find(id int) (*struct{ ID int }, error) {
	if id <= 0 {
		return nil, errors.New("id must be positive")
	}
	return &struct{ ID int }{ID: id}, nil
}
