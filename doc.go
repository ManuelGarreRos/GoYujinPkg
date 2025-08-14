/*
Package goyujin provides a comprehensive audit logging solution for Go applications.

Goyujin (護勇陣) combines the Japanese characters for "protect" (護), "courage" (勇),
and "formation" (陣), representing a protective formation for your application's audit trail.

Key Features:
  - Automatic log rotation by size and age
  - Asynchronous logging with configurable buffers
  - Multiple framework integrations
  - Thread-safe operations
  - Minimal dependencies

Basic Usage:

	logger := goyujin.MustNew()
	defer logger.Close()

	logger.Log(ctx, goyujin.Entry{
		UserID:   "user123",
		Action:   "LOGIN",
		Response: 200,
	})

With Configuration:

	logger, err := goyujin.New(
		goyujin.WithLogDir("./audit"),
		goyujin.WithRotation(24*time.Hour),
		goyujin.WithAsync(1000),
	)

For more examples and documentation, visit: https://github.com/tuempresa/goyujin
*/

package goyujin
