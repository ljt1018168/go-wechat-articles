shutdownDone := make(chan struct{})
go func() {
	defer close(shutdownDone)
	// ... preStop + Shutdown
}()

if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
	panic(err)
}
<-shutdownDone
