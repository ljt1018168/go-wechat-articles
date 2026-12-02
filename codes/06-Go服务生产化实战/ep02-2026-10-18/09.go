var conf = map[string]string{"timeout": "3s", "retries": "3"}

// 每个请求都读
_ = conf["timeout"]
// 配置中心推了一次更新
conf["timeout"] = "5s"
