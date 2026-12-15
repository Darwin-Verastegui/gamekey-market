# AI notes

Curated notes per slice (see `AGENTS.md` §10). The owner reviews and edits each
entry to add what was rejected or changed.

---

## Slice 0: Project Scaffold (2026-12-15)

**What I asked the agent:**
based on AGENTS.md and SPEC.md I asked the agent to start by step 0 of this 
project and after properly done the projects was desplayed on the browser


**What it produced:**

The project structure and files were generated with all the necessary 
connections in place, so the application is fully functional from the 
start. The key files created are:
  - frontend/src/features/home/HomePage.tsx: renders the homepage.
  - backend/internal/platform/db/db.go: establishes the database 
    connection.
  - backend/cmd/api/main.go: handles the application wiring and 
    serves as the API entry point.

**How I verified it:**
- Ran the project locally from scratch with 'make dev'
- Frontend reaches the API ('/health'), API reached the database
- Checked '.gitignore' and '.env.example', no secrets committed
- Compared the dependency list against the stack in SPEC.md  

**What I learned / can now explain:**
- How is the communication flows between frontend -> backend -> database inside the project
- How db.go establishes connections with the DB
- How the project is structure

**What I change or questioned:**
- what ports and services are currectly running?
- what does db.go does? inside the backend/internal/platform/db path
- Change the main header to "Hello World!", so I make sure the 
  rendering is properly done in frontend
- Nothing else change inside the project, no more changes need