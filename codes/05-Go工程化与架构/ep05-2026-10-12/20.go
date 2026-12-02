type Store[T any] struct{ Items []T }

func NewStore[T any]() *Store[T] { return &Store[T]{} }
