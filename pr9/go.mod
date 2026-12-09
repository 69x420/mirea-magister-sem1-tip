module github.com/69x420/mirea-magister-sem1-tip/pr9

go 1.26.0

replace gorm.io/gorm => github.com/go-gorm/gorm v1.31.2

replace gorm.io/driver/postgres => github.com/go-gorm/postgres v1.6.3

replace golang.org/x/crypto => github.com/golang/crypto v0.39.0

replace golang.org/x/text => github.com/golang/text v0.43.0

replace golang.org/x/sys => github.com/golang/sys v0.33.0

replace github.com/jackc/pgx/v5 => github.com/jackc/pgx/v5 v5.7.5

require (
	github.com/go-chi/chi/v5 v5.5.0
	golang.org/x/crypto v0.37.0
	gorm.io/driver/postgres v1.6.3
	gorm.io/gorm v1.31.2
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.10.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)

replace gopkg.in/yaml.v3 => github.com/go-yaml/yaml/v3 v3.0.1

replace gopkg.in/check.v1 => github.com/go-check/check v0.0.0-20161208181325-20d25e280405

replace gorm.io/driver/sqlite => github.com/go-gorm/sqlite v1.6.0

replace golang.org/x/sync => github.com/golang/sync v0.15.0
