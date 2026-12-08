# Go GraphQL CRUD example with null

Implementation create, read, update and delete on Go, with `null` arguments    

To run the program, go to the directory    
`cd examples/crud-null`

Run the example    
`go run main.go`

## Create
`http://localhost:8080/graphql?query=mutation+_{create(name:"Inca Kola",info:"Inca Kola is a soft drink that was created in Peru in 1935 by British immigrant Joseph Robinson Lindley using lemon verbena (wiki)",price:1.99){id,name,info,price}}`

## Read
Get single product by id    
`http://localhost:8080/graphql?query={product(id:1){name,info,price}}`

Get product list    
`http://localhost:8080/graphql?query={list{id,name,info,price}}`

## Update
`http://localhost:8080/graphql?query=mutation+_{update(id:1,price:3.95){id,name,info,price}}`

Clear `info` and `price` with `null` (an argument not given is kept)    
`http://localhost:8080/graphql?query=mutation+_{update(id:1,info:null,price:null){id,name,info,price}}`

## Delete
`http://localhost:8080/graphql?query=mutation+_{delete(id:1){id,name,info,price}}`

## Null in variables
POST a JSON body with `query` and `variables`: an argument given `null` is cleared, one not given is kept    
```sh
curl -H 'Content-Type: application/json' -d '{
  "query": "mutation ($id: Int!, $info: String) { update(id: $id, info: $info) { id name info price } }",
  "variables": {"id": 1, "info": null}
}' http://localhost:8080/graphql
```
