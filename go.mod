module webtyp.com/postgres

go 1.26.8

require (
	github.com/lib/pq v1.12.3
	webtyp.com/fmt v1.0.3
	webtyp.com/model v0.2.35
)

require (
	webtyp.com/ddl v0.0.65
	webtyp.com/device v0.0.0-00010101000000-000000000000
	webtyp.com/storage v0.2.9
)

require webtyp.com/await v0.1.2 // indirect

replace webtyp.com/storage => ../storage

replace webtyp.com/device => ../device
