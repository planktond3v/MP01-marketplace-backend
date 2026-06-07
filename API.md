# Marketplace API Documentation

Base URL: `http://localhost:8080`

All responses use a standard envelope:

```json
{ "success": true, "message": "...", "data": { }, "meta": { } }
```

Authenticated endpoints require a header: `Authorization: Bearer <token>`.

---

## Auth

### POST /api/auth/register
Create an account. `role` is optional (`customer` default; `admin` allowed for seeding).

Request:
```json
{ "name": "Jane", "email": "jane@test.com", "password": "secret123", "role": "customer" }
```
Response `201`:
```json
{ "success": true, "message": "registration successful",
  "data": { "token": "<jwt>", "user": { "id": 1, "name": "Jane", "email": "jane@test.com", "role": "customer" } } }
```
Errors: `400` validation, `409` email already registered.

### POST /api/auth/login
Request:
```json
{ "email": "jane@test.com", "password": "secret123" }
```
Response `200`: same shape as register. Errors: `400` validation, `401` invalid credentials.

---

## Products

### GET /api/products
Public. Query params: `search`, `category`, `page` (default 1), `limit` (default 12).

Response `200`:
```json
{ "success": true, "message": "products fetched",
  "data": [ { "id": 1, "name": "Wireless Mouse", "price": 150000, "stock": 50, "category": "Electronics" } ],
  "meta": { "page": 1, "limit": 12, "total": 4 } }
```

### GET /api/products/:id
Public. `200` with product, `404` if not found.

### POST /api/products  *(admin)*
Request:
```json
{ "name": "Keyboard", "description": "RGB", "price": 750000, "stock": 30, "image_url": "https://...", "category": "Electronics" }
```
Response `201` with created product. Errors: `400`, `401`, `403`.

### PUT /api/products/:id  *(admin)*
Same body as create. `200` updated, `404` not found.

### DELETE /api/products/:id  *(admin)*
`200` deleted, `404` not found.

---

## Orders

### POST /api/orders  *(authenticated)*
Creates an order from cart items; validates stock and decrements it transactionally.

Request:
```json
{ "items": [ { "product_id": 1, "quantity": 2 } ] }
```
Response `201`:
```json
{ "success": true, "message": "order created",
  "data": { "id": 1, "user_id": 1, "total": 300000, "status": "pending",
            "payment_ref": "QRIS-1-1700000000",
            "items": [ { "product_id": 1, "name": "Wireless Mouse", "price": 150000, "quantity": 2, "subtotal": 300000 } ] } }
```
Errors: `400` empty/invalid, `404` product missing, `422` insufficient stock.

### GET /api/orders  *(authenticated)*
Customers get their own orders; admins get all orders. `200`.

### GET /api/orders/:id  *(authenticated)*
`200` order. `403` if a customer requests another user's order. `404` if missing.

### PUT /api/orders/:id/status  *(admin)*
Request:
```json
{ "status": "paid" }
```
Allowed statuses: `pending`, `paid`, `shipped`, `completed`, `cancelled`.
Response `200` with updated order. Errors: `400` invalid status, `404` not found.

---

## Status Codes Summary

| Code | Meaning                |
|------|------------------------|
| 200  | OK                     |
| 201  | Created                |
| 400  | Validation / bad input |
| 401  | Unauthenticated        |
| 403  | Forbidden (role)       |
| 404  | Not found              |
| 409  | Conflict (email taken) |
| 422  | Insufficient stock     |
| 500  | Server error           |
