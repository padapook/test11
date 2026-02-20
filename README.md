# Test ข้อที่ 11
## How to Start the Service
### 1. Start the Database (PostgreSQL)

```bash
docker-compose up -d
```

```bash
docker ps
```

จะเห็น ชื่อ contrainer `test11` รันด้วย port `5433`.

### 2. Start the API Service

```bash
go run cmd/server/main.go
```

เขียนให้ใช้ ยort 3000 `http://localhost:3000`.

### 3. สร้างไฟล์ .env

```bash
touch .env
```

PORT=3000

DB_HOST=localhost
DB_PORT=5433
DB_USER=myuser
DB_PASSWORD=mypassword
DB_NAME=test11
DB_SSLMODE=disable

**เขียน gitignore ไว้แล้ว**

---
