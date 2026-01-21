# Sample Bank - Performance Challenge

Following the instructions of [2024 dev challenge](https://github.com/zanfranceschi/rinha-de-backend-2024-q1?tab=readme-ov-file), this is a study project with other developers that I'm currently mentoring.

## Overall Architecture

Users can reach the system through a NGINX load balancer, where load is being split into N instances.

```mermaid
architecture-beta
    group api[API]

    service users(mdi:users-group-outline)[Users]

    service lb(internet)[Load Balancer] in api

    junction middle in api

    service server1(server)[Instance 1] in api
    service server2(server)[Instance N] in api

    service db(database)[Database] in api

    users:R -- L:lb
    lb:R -- L:middle

    middle:T -- B:server1
    middle:B -- T:server2

    server1:R -- T:db
    server2:R -- B:db
```

## How to Run

Besides running `docker compose up`, you may try spinning up with tilt. Follow the guide on https://docs.tilt.dev/index.html and run `tilt up` in the root folder.
