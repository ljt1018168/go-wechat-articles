var level = new(slog.LevelVar) // 默认 Info

func init() {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,          // 用 LevelVar，运行时可调
		AddSource: false,      // 生产关掉：+74% 成本，换一个会过时的行号
	})
	slog.SetDefault(slog.New(h))
}

// 线上临时排障：level.Set(slog.LevelDebug)
