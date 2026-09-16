After initializing the Spring Boot Java project,
it would not run until the database was sufficiently setup. 
`./mvnw clean test` and `./mvnw spring-boot:run` would both fail with Flyway errors.

I created a practice database and a practice user.
```
createdb practice
psql
```
In psql
```
CREATE USER practice WITH PASSWORD 'xxxxxxxxx';
GRANT ALL PRIVILEGES ON DATABASE practice TO practice;
GRANT USAGE, CREATE ON SCHEMA public TO practice;
ALTER SCHEMA public OWNER TO practice;
```

I updated `application.properties` with database credentials, keeping the secrets in `application-local.properties`. 
`device-health/java/src/main/resources/application.properties`

I added the initial schema to the migration folder. 
`device-health/java/src/main/resources/db/migration/V1__initial_schema.sql`

After that the server would start on port 8080.

```
./mvnw clean test
./mvnw spring-boot:run
```
