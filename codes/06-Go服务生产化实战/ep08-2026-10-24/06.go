func (h wrapB) WithAttrs(attrs []slog.Attr) slog.Handler {
	return wrapB{h.Handler.WithAttrs(attrs)}
}

func (h wrapB) WithGroup(name string) slog.Handler {
	return wrapB{h.Handler.WithGroup(name)}
}
