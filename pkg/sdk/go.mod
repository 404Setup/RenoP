module github.com/404Setup/RenoP/pkg/sdk

go 1.28

require (
	github.com/404Setup/RenoP/pkg/pb v0.0.0
	github.com/MoeForge/moego v0.1.0-alpha.1
	github.com/goccy/go-json v0.12.0
	google.golang.org/protobuf v1.36.12
)

replace github.com/404Setup/RenoP/pkg/pb => ../pb
