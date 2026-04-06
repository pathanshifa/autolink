package smtp

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	FromName string
	FromAddr string
}
