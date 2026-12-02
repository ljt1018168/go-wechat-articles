// go.uber.org/fx@v1.24.0/app.go
func New(opts ...Option) *App {
	...
	app.err = multierr.Append(app.err, ...)
	if err := app.root.invokeAll(); err != nil {
		app.err = err
		...
	}
	return app
}
