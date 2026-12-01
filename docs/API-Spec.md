# Hospital Middleware API Specification

## Base URL

The API is exposed through the Nginx reverse proxy.

**Public Endpoint**

```text
http://localhost:8081
```

**Internal API Server**

```text
http://localhost:8080
```


---

# Authentication

The API uses JWT authentication.

Clients must include the following header when accessing protected endpoints.

```text
Authorization: Bearer <JWT_TOKEN>
```

Protected Endpoint:

- POST /patient/search


---

# 1. Create Hospital Staff

## Endpoint

```
POST /staff/create
```

## Description

Creates a hospital staff account.

## Request Body

```json
{
    "username":"admin",
    "password":"123456",
    "hospital":"HospitalA"
}
```


## Parameters

| Field | Type | Required |
|-|-|-|
| username | string | yes |
| password | string | yes |
| hospital | string | yes |


## Success Response

HTTP Status:

```
201 Created
```

Response:

```json
{
    "message":"Staff created successfully"
}
```


## Error Response

```json
{
    "error":"username already exists"
}
```


---

# 2. Staff Login

## Endpoint

```
POST /staff/login
```


## Description

Authenticates hospital staff and returns a JWT token.

## Request Body

```json
{
    "username":"admin",
    "password":"123456",
    "hospital":"HospitalA"
}
```


## Parameters

| Field | Type | Required |
|-|-|-|
| username | string | yes |
| password | string | yes |
| hospital | string | yes |


## Success Response

HTTP Status:

```
200 OK
```


Response:

```json
{
    "token":"JWT_TOKEN"
}
```


## Error Response

HTTP Status:

```
401 Unauthorized
```


```json
{
    "error":"invalid password"
}
```


---

# 3. Search Patient

## Endpoint

```
POST /patient/search
```


## Authentication

Required:

```
Authorization: Bearer JWT_TOKEN
```


## Description

Searches patient information.

Staff members are only allowed to access patient records belonging to their own hospital.


---

## Request Body

All fields are optional.

```json
{
    "national_id":"1234567890123",
    "passport_id":"",
    "first_name":"ชวัลลักษณ์",
    "middle_name":"",
    "last_name":"",
    "date_of_birth":"",
    "phone_number":"",
    "email":""
}
```


## Search Parameters

| Field | Type |
|-|-|
| national_id | string |
| passport_id | string |
| first_name | string |
| middle_name | string |
| last_name | string |
| date_of_birth | string |
| phone_number | string |
| email | string |


---

## Success Response

HTTP Status:

```
200 OK
```


Example Response:

```json
[
  {
    "first_name_th":"ชวัลลักษณ์",
    "middle_name_th":"",
    "last_name_th":"เกษตรสิน",
    "first_name_en":"Chawanlak",
    "middle_name_en":"",
    "last_name_en":"Kasetsin",
    "date_of_birth":"2004-05-03",
    "patient_hn":"HN001",
    "national_id":"1234567890123",
    "passport_id":"",
    "phone_number":"0924983889",
    "email":"example@email.com",
    "gender":"F",
    "hospital":"HospitalA"
  }
]
```
## Error Responses

### 401 Unauthorized

Missing Authorization Header

```json
{
    "error":"Missing Authorization Header"
}
```

Invalid Token

```json
{
    "error":"Invalid Token"
}
```

---

# Hospital A HIS API Integration

## Endpoint

```
GET https://hospital-a.api.co.th/patient/search/{id}
```


## Parameter

| Name | Description |
|-|-|
| id | National ID or Passport ID |


Example Response:

```
GET https://hospital-a.api.co.th/patient/search/1234567890123
```

If the patient is not found in the local PostgreSQL database, the middleware calls the Hospital A HIS API.

The retrieved patient information is stored locally before being returned to the client.

## Response

```json
{
    "first_name_th":"ชวัลลักษณ์",
    "last_name_th":"เกษตรสิน",
    "first_name_en":"Chawanlak",
    "last_name_en":"Kasetsin",
    "date_of_birth":"2004-05-03",
    "patient_hn":"HN001",
    "national_id":"1234567890123",
    "passport_id":"",
    "phone_number":"0924983889",
    "email":"example@email.com",
    "gender":"F"
}
```

---

# API Flow

```
Client
   |
Login
   |
Generate JWT
   |
Search Patient
   |
Read hospital from JWT
   |
Search Local Database
   |
Found?
 /      \
Yes      No
 |        |
Return    Call Hospital HIS
           |
      Save into Database
           |
        Return Patient

```

## HTTP Status Codes

| Code | Description |
|------|-------------|
|200|Request successful|
|201|Resource created|
|400|Bad request|
|401|Unauthorized|
|404|Resource not found|
|500|Internal server error|