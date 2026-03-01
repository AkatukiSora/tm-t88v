package tmt88v

const defaultBufferSize = 4096

// config holds configuration for the printer connection.
type config struct {
	bufferSize int
}

func defaultConfig() *config {
	return &config{
		bufferSize: defaultBufferSize,
	}
}

// Option is a functional option for configuring the printer or transport.
type Option func(*config)

// WithBufferSize sets the write buffer size for FileTransport.
func WithBufferSize(n int) Option {
	return func(c *config) {
		if n > 0 {
			c.bufferSize = n
		}
	}
}
