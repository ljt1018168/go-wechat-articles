// atoiLoose 是最常见的写法：反正环境变量都对，错误不用管
func atoiLoose(s string) int {
	n, _ := strconv.Atoi(s) // 错误被吞
	return n
}

port := atoiLoose(os.Getenv("PORT"))
ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
