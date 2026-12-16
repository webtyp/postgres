module webtyp.com/postgres

go 1.25.2

require (
	github.com/lib/pq v1.12.3
	webtyp.com/fmt v1.0.3
	webtyp.com/model v0.2.35
)

require (
	webtyp.com/ddl v0.0.65
	webtyp.com/storage v0.2.9
)

replace webtyp.com/storage => ../storage
