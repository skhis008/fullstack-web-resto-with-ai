# SmartResto AI — Full-Stack Self-Order & Restaurant Management System

A full-stack restaurant self-ordering and kitchen/cashier management web application powered by **Go (Gin)**, **Nuxt 4 (Vue 3 & Tailwind CSS v4)**, and **Google Gemini AI**. Customers can scan table QR codes, browse menus, receive personalized AI meal recommendations and real-time cart upsells, place dine-in or takeaway orders, and track order progress live while staff manage menus, tables, kitchen workflows, and payments from dedicated dashboards.

- **Live Frontend:** [smartresto-ai.vercel.app](https://smartresto-ai.vercel.app)

---

## Key Features

### Customer Experience
- **QR Code Table & Takeaway Ordering:** Seamless table selection via QR code scanning (`/order?meja_id=...`) or takeaway flow with instant checkout.
- **Live Order Tracking:** Real-time order status updates (`/track/[kode]`) from order placement to completion.
- **SmartMenu AI Assistant:** Natural-language meal recommendations tailored to customer preferences, category intent (food vs. beverage), and budget (`POST /ai/rekomendasi`), grounded strictly in available database items with automatic multi-model and local fallback resilience.
- **Automated Cart Upselling:** Dynamic AI-driven add-on suggestions triggered automatically as items are added to the cart (`POST /ai/upsell`).

### Staff, Cashier & Admin Dashboard
- **Role-Based Access Control:** Dedicated workflows for **Admin** (`/staff`), **Cashier** (`/kasir`), and **Kitchen** staff with JWT authentication.
- **Kitchen & Cashier Workflow:** Real-time order queue management (`pending` -> `dimasak` -> `selesai`) and payment settlement (`belum_bayar` -> `lunas`).
- **Menu & Table QR Management:** Full CRUD operations for restaurant menus (with automatic IDR Rupiah thousands formatting) and tables with downloadable PNG QR codes.
- **AI Menu Copywriter:** One-click appetizing menu descriptions and flavor tags generated via Gemini AI (`POST /ai/deskripsi`).
- **Interactive API Docs:** Built-in Swagger UI available at `/swagger/index.html`.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Backend** | Go 1.26, Gin Web Framework, GORM, PostgreSQL (Supabase) / SQLite, JWT Auth, Swaggo |
| **Frontend** | Nuxt 4, Vue 3, TypeScript, Tailwind CSS v4, Bun, Vercel |
| **AI Integration** | Google GenAI SDK (`gemini-flash-lite-latest`, `gemini-3.5-flash-lite`, `gemini-3.6-flash`, `gemini-3.1-flash-lite`, `gemini-flash-latest` with multi-model & local fallback) |
| **Infrastructure** | Docker, Docker Compose (Multi-stage Alpine & Bun builds) |

---

## Project Structure

```text
fullstack-ai/
├── docker-compose.yml       # Multi-container orchestration (Backend + Frontend)
├── backend/                 # Go Gin REST API & Gemini AI service
│   ├── config/              # Database & environment setup
│   ├── controllers/         # Auth, Menu, Meja, Pesanan, and AI handlers
│   ├── docs/                # Auto-generated Swagger documentation
│   ├── middleware/          # JWT & role-based authentication middleware
│   ├── models/              # GORM database schemas
│   ├── utils/               # Prompt sanitization & helper utilities
│   ├── Dockerfile           # Multi-stage Go build
│   └── main.go              # Entry point & CORS/route configuration
└── frontend/                # Nuxt 4 web application
    ├── app/
    │   ├── assets/css/      # Tailwind CSS v4 entry point
    │   ├── components/      # MenuCard, SmartAiBox, CartPanel, QrScannerModal
    │   ├── composables/     # useApi, useAuth, useCart (global state)
    │   ├── middleware/      # Route auth protection
    │   ├── pages/           # index, login, order, track/[kode], staff, kasir
    │   ├── services/        # Typed API service layer
    │   └── types/           # TypeScript interfaces
    └── Dockerfile           # Multi-stage Bun production build
```

---

## Getting Started

### Prerequisites
- [Docker](https://docs.docker.com/get-docker/) & Docker Compose (or Go 1.26+ & Bun for local setup)
- A valid **Google Gemini API Key** from [Google AI Studio](https://aistudio.google.com/)

### 1. Clone the Repository
```bash
git clone [https://github.com/skhis008/fullstack-ai.git](https://github.com/skhis008/fullstack-ai.git)
cd fullstack-ai
```

### 2. Configure Environment Variables
Create a `.env` file inside `backend/` based on `backend/.env.example`:
```bash
cp backend/.env.example backend/.env
```
Update `backend/.env` with your credentials:
```env
PORT=8080
DATABASE_URL=your_postgresql_connection_string
JWT_SECRET=your_super_secret_jwt_key
GEMINI_API_KEY=your_google_gemini_api_key
```

*(Optional)* Configure `frontend/.env` if running outside Docker:
```env
NUXT_PUBLIC_API_BASE=http://localhost:8080
```

### 3. Run with Docker Compose (Recommended)
```bash
docker compose up -d --build
```

Once running, access the services at:
- **Frontend App:** `http://localhost:3000`
- **Backend API:** `http://localhost:8080`
- **Swagger UI:** `http://localhost:8080/swagger/index.html`

---

## Local Development (Without Docker)

**Start the Go Backend:**
```bash
cd backend
go mod download
go run .
```

**Start the Nuxt Frontend:**
```bash
cd frontend
bun install
bun run dev
```

---

## API Overview

| Method | Endpoint | Access | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Server health check |
| `GET` | `/menu` | Public | Retrieve all menu items |
| `GET` | `/meja` | Public | Retrieve all restaurant tables |
| `POST` | `/pesanan` | Public | Submit a new customer order |
| `GET` | `/pesanan/:id/qr` | Public | Generate order QR code |
| `GET` | `/pesanan/track/:kode` | Public | Track order status by order code |
| `POST` | `/ai/rekomendasi` | Public | Get AI menu recommendations by preference |
| `POST` | `/ai/upsell` | Public | Get AI add-on suggestion for current cart |
| `POST` | `/auth/login` | Public | Staff login (returns JWT token) |
| `POST` | `/auth/register` | Admin | Register new staff account (`admin`, `kasir`, `dapur`) |
| `GET` | `/pesanan` | Staff | View all incoming orders |
| `GET` | `/pesanan/:id` | Staff | View specific order details |
| `PATCH` | `/pesanan/:id/status` | Staff | Update kitchen preparation status |
| `PATCH` | `/pesanan/:id/bayar` | Staff/Kasir | Mark order as paid |
| `POST` | `/menu` | Admin | Create a new menu item |
| `PUT` | `/menu/:id` | Admin | Update an existing menu item |
| `DELETE` | `/menu/:id` | Admin | Delete a menu item |
| `POST` | `/meja` | Admin | Add a new restaurant table |
| `GET` | `/meja/:id/qr` | Admin | Generate downloadable table QR code PNG |
| `POST` | `/ai/deskripsi` | Admin | Generate AI menu description & flavor tags |

---

## Author

**Alif Fahri Octavianto** ([@skhis008](https://github.com/skhis008))
