## EasySwap Web Server Backend project
EasySwapBackend is a service that implements the backend logic for the EasySwap web server.

## Prerequisites
### Mysql & Redis
You should get your MYSQL & Redis running and create a database inside. MYSQL & Redis inside docker is recommended for local testing.

For more information about the table creation statement, see the EasySwapSync repository.

### Set Config file
Copy config/config.toml.example to config/config.toml. 
And modify the config file according to your environment, especially the mysql and redis connection information.
And set contract address in config file.

## Run
Run command below in the root directory.
```shell
go run ./src/main.go