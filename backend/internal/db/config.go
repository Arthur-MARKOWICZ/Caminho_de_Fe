package db

// DefaultMaxConns é o teto de conexões quando Config.MaxConns não é informado:
// cabe numa VPS pequena e compartilhada.
const DefaultMaxConns = 5

// Config identifica o learner store (PostgreSQL) e limita o pool de conexões.
type Config struct {
	// URL de conexão no formato postgres://usuario:senha@host:porta/banco?params.
	URL string
	// MaxConns é o máximo de conexões abertas; <= 0 usa DefaultMaxConns.
	MaxConns int
}

func (c Config) maxConns() int {
	if c.MaxConns <= 0 {
		return DefaultMaxConns
	}
	return c.MaxConns
}
