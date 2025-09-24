This a dummy todo list API exprementing with GIN basics like middleware, routes, models, handlers, helper.

http://localhost:8080/
# AUTH
## 1. CREATE AN ACCOUNT
`Method: POST` 
`Endpoint: /signup`

### Body

```json 
{
"username":"Victor",
"passkey":123456
}
```

### Response

```json
{
    "message":"Registration Successfull"
}
```

## 2 SIGNIN 
`Method: POST` 
`Endpoint: /signup`

### Body 

```json 
 {
"username":"Victor",
"passkey":123456
}
```

### Response

```json
{
    "message":"Login Successfull"
}
```

# TODO

## 1. CREATE TODO

`Method: POST`
`Endpoint: /todo/create`

### Body
```json
{
    "userid":"Victor",
    "taskname":"Fivesome"
}
```

### Response
```json 
{
    "userid": "Victor",
    "id": 1,
    "taskname": "Fivesome",
    "time": "2025-09-24 910:10:20",
    "finished": false
}
```