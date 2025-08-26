# ms-bagus-scheduler

###### version: v0.5

###### Last Update: 2025-05-31

### Programming Language

- [go1.20 windows/amd64]

### Framework

- [GIN]

#### The diagram:

![golang clean architecture](clean-architecture.png)

The explanation about this project's structure  can read from this medium's post : https://medium.com/@imantumorang/golang-clean-archithecture-efd6d7c43047

### How to Deploy on Localhost

```
go run .
```

### How to Test on Localhost or Development Server

```
go test bitbucket.org/ms-bagus-scheduler/test/
```

### Environment Variables (Development)
These are variables defined outside the application through functionalities provided by the operating system or microservices environment. The DevOps team needs to know the name, value, description, and location of each environment variable.

| Name                      | Description                                                                       |
|---------------------------|-----------------------------------------------------------------------------------|
| GIN_MODE                  | The mode in which Gin framework runs (e.g., `debug`, `release`).                  |
| DB_NAME                   | The name of the database used for storing data.                                   |
| DB_SCHEMA                 | The schema name within the database to store the tables.                          |
| DB_HOST                   | The host address of the database server (e.g., `localhost` or IP address).        |
| DB_PORT                   | The port on which the database is listening (e.g., `5432` for PostgreSQL).        |
| DB_USER                   | The username used to authenticate to the database.                                |
| DB_PASSWORD               | The password associated with the database username.                               |
| DB_SSL_MODE               | SSL mode for database connection (e.g., `disable` or `require`).                  |
| MINUTE_QUERY_FAIL         | The number of minutes to wait before considering a query to have failed.          |
| SERVICE_HOST              | The host address of the service (usually `0.0.0.0` to listen on all interfaces).  |
| SERVICE_PORT              | The port the service will listen on (e.g., `8081`).                               |