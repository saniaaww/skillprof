
# SkillProf — Student Portfolio and Competency Validation System

**Show Your Skills. Prove Your Value.**

SkillProf is a web-based application designed to help university students document, manage, and validate their portfolios and competencies.

The platform allows students to submit their projects, certificates, organizational experiences, internships, achievements, and skills along with supporting evidence. Submitted portfolios and competencies can be reviewed and validated by authorized lecturers or validators.

SkillProf aims to provide a centralized platform for documenting student achievements and establishing credible records of their competencies through a structured validation process.

## 1. Project Objectives

The main objectives of SkillProf are:

- Provide a centralized platform for managing student portfolios.
- Help students document their academic and non-academic achievements.
- Provide a structured process for validating student competencies.
- Allow authorized validators to review portfolio submissions and supporting evidence.
- Help academic administrators monitor student portfolio and competency records.

## 2. User Roles and Permissions

SkillProf has three main user roles:

| Role | Description | Permissions |
|---|---|---|
| Admin | Manages application categories and has access to validation management. | Create, view, update, and delete portfolio categories and competency categories. View and decide validation requests. |
| Validator | Reviews and validates student portfolio and competency submissions. | View validation requests, examine submitted information, and approve, reject, or request revisions. |
| Student | Manages personal portfolios and competencies. | Create and manage personal portfolios, competencies, supporting evidence, submit validation requests, and view validation results. |

## 3. Main Features

### Authentication and Authorization
- User registration and login.
- JWT-based authentication.
- Password hashing using bcrypt.
- Token verification and refresh.
- Role-Based Access Control (RBAC).
- Authentication and role middleware.
- Ownership-based access control.

### Portfolio Management
- Create, view, update, and delete portfolios.
- Document projects, certificates, experiences, and achievements.
- Organize portfolios by category.
- Apply ownership-based access restrictions.

### Evidence Management
- Add supporting evidence to portfolios.
- View, update, and delete portfolio evidence.
- Support different evidence types, including certificates, documents, photos, and links.
- Associate evidence with its corresponding portfolio.

### Competency Management
- Manage student competencies.
- Organize competencies by competency category.
- Store competency descriptions and proficiency levels.
- Apply ownership-based access restrictions.

### Category Management
- Manage portfolio categories.
- Manage competency categories.
- Restrict category creation, updating, and deletion to Admin.
- Allow authenticated users to view category information.

### Portfolio and Competency Validation
- Submit portfolios or competencies for validation.
- Review submitted information and supporting evidence.
- Approve, reject, or request revisions.
- Provide validation notes and feedback.
- Allow students to resubmit submissions requiring revisions.

### Validation History
- View previous validation records.
- Track validation status changes.
- Record the user responsible for each status change.
- Maintain validation notes and history.

## 4. Portfolio and Competency Categories

Students can document the following types of achievements:

| Category | Description |
|---|---|
| Projects | Software projects, applications, research projects, and other works. |
| Certificates | Training, workshops, seminars, and professional certifications. |
| Experiences | Organizational activities, volunteering, internships, and committee experiences. |
| Achievements | Competitions, awards, and academic or non-academic accomplishments. |
| Competencies | Technical and non-technical skills supported by relevant information and evidence. |

Each portfolio entry can contain descriptions and supporting evidence such as documents, images, or external links.

## 5. Validation Workflow

The validation process follows these steps:

1. Students register and log in to the application.
2. Students create portfolio entries or competencies.
3. Students add supporting evidence when applicable.
4. Students submit a portfolio or competency for validation.
5. Validators or Admin review the submitted information.
6. The reviewer provides a decision:
   - **Approved:** The submission is accepted.
   - **Revision Required:** The student must improve or complete the submission.
   - **Rejected:** The submission is not accepted.
7. If revision is required, students update their submissions and resubmit them.
8. The system records every validation status change in the validation history.

### Validation Status

| Status | Description |
|---|---|
| `pending` | The validation request is waiting for review. |
| `approved` | The submission has been approved. |
| `rejected` | The submission has been rejected. |
| `revision_required` | The submission requires corrections or additional evidence. |

## 6. Database Design

SkillProf uses PostgreSQL as its relational database management system.

The implemented database consists of the following 10 tables:

| Table | Description |
|---|---|
| `roles` | Stores application user roles. |
| `users` | Stores user account information. |
| `auth_sessions` | Stores authentication session and refresh token information. |
| `categories` | Stores portfolio categories. |
| `competency_categories` | Stores competency categories. |
| `portfolios` | Stores student portfolio records. |
| `portfolio_evidences` | Stores supporting portfolio evidence. |
| `competencies` | Stores student competency information. |
| `validations` | Stores validation requests and decisions. |
| `validation_history` | Stores validation status changes and history. |

### Entity Relationship Diagram (ERD)

The database relationships are documented in:

`docs/database/erd.md`

The ERD describes the relationships between users, roles, portfolios, competencies, evidence, and validation records.

## 7. Project Architecture

SkillProf uses Clean Architecture principles to separate application responsibilities and improve maintainability.

### Project Structure

```text
skillprof/
│
├── app/
│   ├── delivery/
│   │   └── http/
│   │       ├── auth_delivery.go
│   │       ├── category_delivery.go
│   │       ├── competency_category_delivery.go
│   │       ├── competency_delivery.go
│   │       ├── evidence_delivery.go
│   │       ├── portfolio_delivery.go
│   │       └── validation_delivery.go
│   │
│   ├── model/
│   │
│   ├── repository/
│   │
│   └── service/
│
├── config/
│   ├── app.go
│   ├── env.go
│   └── logger.go
│
├── database/
│   └── postgres.go
│
├── docs/
│   ├── api/
│   ├── database/
│   ├── brief-aldha.md
│   └── brief-cybil.md
│
├── middleware/
│   ├── auth_middleware.go
│   ├── request_logger.go
│   └── role_middleware.go
│
├── migrations/
│
├── routes/
│   ├── auth_routes.go
│   ├── category_routes.go
│   ├── competency_routes.go
│   ├── evidence_routes.go
│   ├── portfolio_routes.go
│   └── validation_routes.go
│
├── seeds/
│   └── 000001_seed_initial_data.sql
│
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
└── README.md
```

### Architecture Responsibilities

| Layer | Responsibility |
|---|---|
| Model | Defines application entities and request/response structures. |
| Repository | Handles database operations and data access. |
| Service | Handles application logic and business rules. |
| Delivery | Handles HTTP requests and API responses. |
| Config | Manages application configuration and logging. |
| Database | Manages PostgreSQL connections. |
| Middleware | Handles authentication, authorization, and request logging. |
| Routes | Registers API endpoints and connects them to delivery handlers. |
| Main | Initializes application dependencies and starts the server. |

## 8. Technologies Used

| Technology | Purpose |
|---|---|
| Go | Backend programming language. |
| Fiber v2 | Web framework for RESTful API development. |
| PostgreSQL | Relational database management system. |
| pgx/v5 | PostgreSQL driver and connection pool. |
| JWT | Token-based authentication. |
| bcrypt | Password hashing. |
| godotenv | Environment variable configuration. |
| Lumberjack | Log rotation and file management. |
| Git | Version control. |
| GitHub | Source code hosting and team collaboration. |
| Thunder Client | API testing. |

## 9. API Endpoints

SkillProf provides RESTful API endpoints for the following modules.

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/auth/register` | Register a new user. |
| POST | `/auth/login` | User login. |
| POST | `/auth/logout` | User logout. |
| POST | `/auth/refresh` | Refresh authentication token. |
| GET | `/auth/me` | Get authenticated user information. |
| POST | `/auth/verify-token` | Verify authentication token. |

### Categories

| Method | Endpoint | Description |
|---|---|---|
| POST | `/categories/` | Create category. |
| GET | `/categories/` | Get all categories. |
| GET | `/categories/:id` | Get category by ID. |
| PUT | `/categories/:id` | Update category. |
| DELETE | `/categories/:id` | Delete category. |

### Competency Categories

| Method | Endpoint | Description |
|---|---|---|
| POST | `/competency-categories/` | Create competency category. |
| GET | `/competency-categories/` | Get all competency categories. |
| GET | `/competency-categories/:id` | Get competency category by ID. |
| PUT | `/competency-categories/:id` | Update competency category. |
| DELETE | `/competency-categories/:id` | Delete competency category. |

### Portfolios

| Method | Endpoint | Description |
|---|---|---|
| POST | `/portfolios/` | Create portfolio. |
| GET | `/portfolios/` | Get portfolios. |
| GET | `/portfolios/:id` | Get portfolio by ID. |
| PUT | `/portfolios/:id` | Update portfolio. |
| DELETE | `/portfolios/:id` | Delete portfolio. |

### Competencies

| Method | Endpoint | Description |
|---|---|---|
| POST | `/competencies/` | Create competency. |
| GET | `/competencies/` | Get competencies. |
| GET | `/competencies/:id` | Get competency by ID. |
| PUT | `/competencies/:id` | Update competency. |
| DELETE | `/competencies/:id` | Delete competency. |

### Portfolio Evidences

| Method | Endpoint | Description |
|---|---|---|
| POST | `/portfolios/:id/evidences/` | Add evidence to portfolio. |
| GET | `/portfolios/:id/evidences/` | Get portfolio evidences. |
| GET | `/evidences/:id` | Get evidence by ID. |
| PUT | `/evidences/:id` | Update evidence. |
| DELETE | `/evidences/:id` | Delete evidence. |

### Validations

| Method | Endpoint | Description |
|---|---|---|
| POST | `/validations/` | Submit validation request. |
| GET | `/validations/` | Get validation requests. |
| GET | `/validations/:id` | Get validation details. |
| PATCH | `/validations/:id/decision` | Submit validation decision. |
| POST | `/validations/:id/resubmit` | Resubmit revised validation. |
| GET | `/validations/:id/history` | Get validation history. |

### Health Check

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Check application status. |
| GET | `/health/database` | Check database connection. |

**Note:** Protected endpoints require a valid JWT Bearer Token in the Authorization header.

```http
Authorization: Bearer <your_access_token>
```

## 10. Installation and Setup

### Prerequisites

Make sure the following tools are installed:

- Go
- PostgreSQL
- Git
- Visual Studio Code (recommended)
- Thunder Client (for API testing)

### 1. Clone the Repository

```bash
git clone https://github.com/saniaaww/skillprof.git
cd skillprof
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Copy `.env.example` to `.env` and update the configuration according to your local environment.

```bash
cp .env.example .env
```

Example configuration:

```env
APP_NAME=SkillProf
APP_ENV=development
APP_PORT=3000

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=skillprof
DB_SSL_MODE=disable

JWT_SECRET=your_jwt_secret
JWT_EXPIRES_IN=1
JWT_REFRESH_EXPIRES_IN=168
```

**Important:** Never commit your actual `.env` file or expose database credentials and JWT secrets.

### 4. Create the Database

Create a PostgreSQL database named `skillprof`.

```sql
CREATE DATABASE skillprof;
```

### 5. Run Database Migrations

Execute the migration SQL files in the `migrations/` directory in numerical order, from `000001` to `000010`.

After applying the migrations, run the initial seed file:

```bash
psql -U postgres -d skillprof -f seeds/000001_seed_initial_data.sql
```

### 6. Run the Application

```bash
go run .
```

The application will run at:

```text
http://localhost:3000
```

### 7. Verify the Application

Check the application status:

```http
GET http://localhost:3000/health
```

Check the database connection:

```http
GET http://localhost:3000/health/database
```

## 11. Testing

Run the Go test suite:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

API endpoints can be tested using Thunder Client.

## 12. Team Members and Responsibilities

| Member | Role | Responsibilities |
|---|---|---|
| Saniyatul Warda | Git Master & Backend Setup Developer | Project setup, configuration, database connection, logging, authentication, authorization, and system integration. |
| Edgina Cybil | Database Developer | Database design, ERD, migrations, models, repositories, category management, and database testing. |
| Aldha Zahro M | Backend Feature Developer | Portfolio management, evidence management, validation submissions, validation processes, and validation history. |

## 13. GitHub Collaboration Workflow

The project uses a feature-branch workflow to support collaborative development.

1. The Git Master creates and manages the main repository.
2. Each team member works on a separate feature branch.
3. Changes are committed in small, incremental commits.
4. Team members push their branches to GitHub.
5. Team members create Pull Requests targeting `main`.
6. Changes are reviewed and approved before merging.
7. Team members synchronize their local repositories with the updated `main` branch.

### Branch Naming Convention

| Branch | Purpose |
|---|---|
| `main` | Main application branch. |
| `feature/project-setup` | Initial project configuration. |
| `feature/authentication` | Authentication implementation. |
| `feature/database` | Database schema and repository. |
| `feature/portfolio-management` | Student portfolio management. |
| `feature/backend-integration-aldha` | Backend feature integration. |
| `feature/role-based-access-control` | Role-based access control for categories. |

---

**SkillProf — Show Your Skills. Prove Your Value.**
