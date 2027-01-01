# SimpleRateLimiter

Simple rate limiter as the name implies is an embarrassingly simple rate limiter.
I wouldn't use this in production.

the package exports a `RateLimiter` struct that satisfies the `http.Handler` interface.
To use it, run
`go run ./cmd/start.go -serverUrl <destination_url> -port <server_port>`
