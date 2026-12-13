# REST JSON examples — Movie Rentals Go API

Sample bodies for Postman, Insomnia, or `curl`. Base paths:

- Docker Compose: `http://localhost:8092`
- `go run ./cmd/api`: `http://localhost:8080`

All JSON requests use header `Content-Type: application/json`. Authenticated routes use `Authorization: Bearer <token>`.

**Development admin:** `admin@example.com` / `admin123456`.

## Suggested order

1. Health
2. Admin login → create movie
3. Client register
4. Create rental (`due_date` in `YYYY-MM-DD`)
5. Client rental history
6. Optional: return rental with `returned_at`

---

### GET `/health`

**Auth:** public

**Response (200):**

```json
{
  "status": "ok"
}
```

---

### POST `/api/v1/auth/admin/login`

**Auth:** public

**Request:**

```json
{
  "email": "admin@example.com",
  "password": "admin123456"
}
```

**Response (200):** `token`, `role`: `admin`, `user`.

---

### POST `/api/v1/movies`

**Auth:** admin

**Request:**

```json
{
  "title": "Cidade de Deus",
  "director": "Fernando Meirelles",
  "release_year": 2002
}
```

**Response (201):** movie with `id`, `title`, `director`.

---

### POST `/api/v1/auth/client/register`

**Auth:** public

**Request:**

```json
{
  "name": "Client",
  "email": "client@example.com",
  "password": "secret123",
  "phone": "11999999999",
  "cep": "01310100",
  "number": "1"
}
```

**Response (201):** `token`, `role`: `client`, `user`.

---

### POST `/api/v1/rentals`

**Auth:** client

**Request:**

```json
{
  "movie_id": 1,
  "price_cents": 900,
  "due_date": "2026-12-20"
}
```

**Response (201):**

```json
{
  "id": 1,
  "movie_id": 1,
  "price_cents": 900,
  "due_date": "2026-12-20",
  "status": "open",
  "fine_cents": 0,
  "overdue": false
}
```

---

### POST `/api/v1/rentals/{id}/return`

**Auth:** client

**Request (optional body):**

```json
{
  "returned_at": "2026-12-22"
}
```

If omitted, the server uses the current date. Response includes `fine_cents` when returned after `due_date` (`FINE_PER_DAY_CENTS` per calendar day).

---

### GET `/api/v1/clients/me/rentals`

**Auth:** client

**Response (200):** rentals for the authenticated client (may include `overdue`, `projected_fine_cents` on open items).

---

### GET `/api/v1/address/cep/01310100`

**Auth:** public

**Response (200):** ViaCEP address payload.