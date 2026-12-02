defer resp.Body.Close()
io.Copy(io.Discard, resp.Body) // 读完才能复用连接
