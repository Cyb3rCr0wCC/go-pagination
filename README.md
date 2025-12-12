### Golang Offset + Cursor Pagination implementation

So basically i created this repo to demonstrate performance difference between `offset` and `cursor` based pagination without using `ORM` package.



#### How to test

1. First initiate you databse in postgresql:

   ``````sh
   bash preparedb.sh
   ``````

2. Run offset pagination:

   ``````bash
   cd offset
   go run main.go
   ``````

3. Observe response time for pagination request:

   ``````bash
   curl -s -w "Total time: %{time_total}s\n" "http://localhost:8080/items?page=50000000&limit=10"
   ``````

4. Run cursor pagination:

   ``````bash
   cd cursor
   go run main.go
   ``````

5. Observe response time for cursor pagination:

   ``````bash
   curl -s -w "Total time: %{time_total}s\n" "http://localhost:8080/items?cursor=NTAwMDAwMDA="
   ``````



