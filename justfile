db_host := "172.28.0.10"

votes-count:
    cqlsh 172.28.0.10 \
        -e "SELECT votes FROM elections.votes;" \
    | head -n -2 \
    | tail -n +5 \
    | awk '{s+=$1} END {print s}'

clear:
    go run cmd/* lists-example.json clear

vote district="1" party="1" candidate="1":
    go run cmd/* lists-example.json vote {{district}} {{party}} {{candidate}}

retry-vote uuid district="1" party="1" candidate="1":
    go run cmd/* lists-example.json retry-vote {{district}} {{party}} {{candidate}} {{uuid}}

vote-load type="dirchlet" time="10" count="10000":
    go run cmd/* lists-example.json vote-load {{type}} {{time}} {{count}}

results:
    go run cmd/* lists-example.json results

official-results:
    go run cmd/* lists-example.json official-results

compare-results:
    go run cmd/* lists-example.json compare-results

cassandra-start:
    docker-compose up

cqlsh host=db_host:
    cqlsh {{host}}

load-schema host=db_host schema_file="cassandra/schema.cql":
    cqlsh -f {{schema_file}} {{host}}
