if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
	return
}
// 以为到这儿就"优雅退出完成"了
return
