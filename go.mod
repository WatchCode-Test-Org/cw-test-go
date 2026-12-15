module example.com/cw-test-go

go 1.21

// Old versions on purpose: see expected-findings.json
require (
	github.com/dgrijalva/jwt-go v3.2.0+incompatible
	golang.org/x/crypto v0.0.0-20200115085410-6d4e4cb37c7d
	golang.org/x/text v0.3.5
	gopkg.in/yaml.v2 v2.2.2
)
