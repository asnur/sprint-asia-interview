# Sprint Asia Interview - Study Cases

Repository ini berisi solusi untuk study case interview di Sprint Asia. Terdapat 2 study case yang dikerjakan:

## 📂 Struktur Repository

```
sprint-asia-interview/
├── study-case-1/          # Grading Students Algorithm
└── study-case-2/          # Todo List REST API
    └── todo-list-be/
```

## 📋 Study Cases

### Study Case 1: Grading Students Algorithm

Program untuk membulatkan nilai siswa berdasarkan aturan tertentu.

**Deskripsi:**
- Jika nilai >= 38 dan selisih dengan kelipatan 5 berikutnya < 3, maka nilai dibulatkan
- Jika nilai < 38, nilai tidak dibulatkan (nilai gagal)

**Contoh:**
- Input: `[73, 67, 38, 33]`
- Output: `[75, 67, 40, 33]`

**Cara Menjalankan:**
```bash
cd study-case-1
go run main.go
```

**Dokumentasi Lengkap:** [study-case-1/README.md](./study-case-1/README.md)

---

### Study Case 2: Todo List REST API

Aplikasi backend RESTful API untuk manajemen Todo List dengan fitur authentication, tasks, dan subtasks.

**Teknologi:**
- Go 1.23.0
- Fiber v2 (Web Framework)
- PostgreSQL (Database)
- Redis (Caching)
- JWT (Authentication)
- Swagger (API Documentation)

**Fitur Utama:**
- ✅ User Authentication & Authorization
- ✅ Task Management (CRUD)
- ✅ Subtask Management (CRUD)
- ✅ Auto-complete parent task
- ✅ Redis Caching
- ✅ Clean Architecture
- ✅ Swagger Documentation

**Cara Menjalankan:**
```bash
cd study-case-2/todo-list-be
make docker-up
make migrate-up
make run
```

**Dokumentasi Lengkap:** [study-case-2/todo-list-be/README.md](./study-case-2/todo-list-be/README.md)

**API Documentation:** `http://localhost:8080/swagger/index.html`

---

## 🚀 Quick Start

### Prerequisites

- Go 1.23.0 atau lebih tinggi
- Docker & Docker Compose (untuk study case 2)
- PostgreSQL (untuk study case 2)
- Redis (untuk study case 2)
- Make (untuk study case 2)

### Clone Repository

```bash
git clone <repository-url>
cd sprint-asia-interview
```

### Menjalankan Study Case 1

```bash
cd study-case-1
go run main.go
```

### Menjalankan Study Case 2

```bash
cd study-case-2/todo-list-be

# Setup environment variables
cp .env.example .env

# Start database & redis
make docker-up

# Run migrations
make migrate-up

# Run application
make run
```

## 📝 Catatan

Setiap study case memiliki README masing-masing dengan dokumentasi lengkap tentang:
- Deskripsi masalah
- Solusi yang diimplementasikan
- Cara instalasi dan menjalankan
- Contoh penggunaan
- Testing (jika ada)

## 👨‍💻 Author

Asnur Ramdani

## 📄 License

This project is created for interview purposes.
