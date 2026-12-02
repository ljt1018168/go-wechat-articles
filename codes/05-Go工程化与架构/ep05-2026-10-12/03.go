// domain/domain.go（节选）
type Config struct {
	Addr  string
	DSN   string
	Level slog.Level
	Trace bool
}

func LoadConfig() *Config                     { ... }
func NewLogger(cfg *Config) *slog.Logger      { ... }
func OpenDB(cfg *Config) (*DB, error)         { ... }
func NewCache(cfg *Config) *Cache             { ... }

type UserRepo interface {
	FindByID(ctx context.Context, id int64) (string, error)
}

func NewUserRepo(db *DB, log *slog.Logger) *PGRepo          { ... }  // *PGRepo 实现 UserRepo
func NewOrderService(repo UserRepo, log *slog.Logger) *OrderService { ... }
func NewServer(cfg *Config, svc *OrderService, cache *Cache, log *slog.Logger) *Server { ... }
func NewBroker(cfg *Config) (*Broker, error)                 { ... }
