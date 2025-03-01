# TODO API in Go

A secure, production-ready TODO API written in Go using the Gin web framework. It features user authentication, role-based access control, and a fully documented API interface.

---

## 🚀 Features

* ✅ JWT-based authentication (Login & Register)
* 👥 Role-based access control (`admin`, `user`)
* 📋 Full CRUD for TODO items
* 🗃️ SQLite storage (easily replaceable with PostgreSQL/MySQL)
* 📖 Interactive Swagger API documentation
* 🧪 Modular structure for unit testing

---

## 📁 Project Structure

```
todo-api/
├── main.go               # Entry point
├── db/                   # Database initialization and migrations
├── models/               # Data models and DB schema
├── handlers/             # HTTP route handlers (auth, todos)
├── services/             # Business logic and helpers (JWT, password handling)
├── middleware/           # Middleware for JWT verification, role validation
├── docs/                 # Auto-generated Swagger docs
├── go.mod / go.sum       # Go module dependencies
```

---

## 🛠️ Setup Instructions

### 📦 Clone & Install Dependencies

```bash
git clone https://github.com/bisht-yashwant/my-go-todo-app.git
cd my-go-todo-app
go mod tidy
```

### ▶️ Run the App

```bash
go run main.go
```

Or if you've built the binary:

```bash
./my-go-todo-app
```

App is now running at: [http://localhost:8080](http://localhost:8080)

---

## 🔐 Authentication Flow

### 🔹 Register

```http
POST /register
Content-Type: application/json
{
  "email": "user@example.com",
  "password": "yourpassword"
}
```

### 🔹 Login

```http
POST /login
Content-Type: application/json
{
  "email": "user@example.com",
  "password": "yourpassword"
}
```

✅ Successful response:

```json
{ "token": "<JWT Token>" }
```

📌 Use this token in all authorized requests:

```http
Authorization: Bearer <token>
```

---

## ✅ TODO Endpoints

| Method | Endpoint    | Auth | Description                    |
| ------ | ----------- | ---- | ------------------------------ |
| GET    | /todos      | ✅    | Get all TODOs (user-specific)  |
| POST   | /todos      | ✅    | Create new TODO                |
| GET    | /todos/{id} | ✅    | Get specific TODO (auth check) |
| PUT    | /todos/{id} | ✅    | Update TODO (owner or admin)   |
| DELETE | /todos/{id} | ✅    | Delete TODO (owner or admin)   |

---

## 📚 Swagger Documentation

### 🧭 Explore the API via Swagger UI:

[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### 🛠️ Generate Swagger Docs:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init
```

---

## 🧪 Quick API Test with cURL

### ➕ Create TODO

```bash
curl -X POST http://localhost:8080/todos \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Read Go docs", "description":"at go.dev"}'
```

---

## 🔒 User Roles

* **admin** — Can manage all users' TODOs
* **user** — Can manage only their own TODOs

---

## 🐳 Docker

Coming soon: Add Dockerfile & docker compose for easy deployment


## Screenshot

![Alt text](./docs/Screenshot.png)


---

## 📝 License

This project is licensed under the MIT License.

---

## 🙌 Credits

* [Gin](https://github.com/gin-gonic/gin)
* [JWT Go](https://github.com/golang-jwt/jwt)
* [Swaggo](https://github.com/swaggo/gin-swagger)

---

## 🔭 Future Improvements

* ✅ Add unit tests and CI
* 🔁 Implement refresh tokens
* 🧱 Add rate-limiting middleware
* 🐳 Docker & deployment pipeline
* 🧪 API test coverage reports
