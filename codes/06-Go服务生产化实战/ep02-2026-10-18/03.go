v, ok := os.LookupEnv("PORT")
// 未设置:      ok=false value=""       atoi 报 invalid syntax
// 设成空串:    ok=true  value=""       atoi 报 invalid syntax
// 设成 " ":    ok=true  value=" "      atoi 报 invalid syntax
