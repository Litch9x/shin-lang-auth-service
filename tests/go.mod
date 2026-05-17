module github.com/shin-lang/auth-service/tests

go 1.22

require (
	github.com/shin-lang/auth-service v0.0.0
	github.com/stretchr/testify v1.9.0
	github.com/testcontainers/testcontainers-go v0.33.0
	github.com/testcontainers/testcontainers-go/modules/postgres v0.33.0
)

replace github.com/shin-lang/auth-service => ../
