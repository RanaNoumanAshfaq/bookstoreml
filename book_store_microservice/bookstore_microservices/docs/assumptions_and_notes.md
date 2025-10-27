# Assumptions and Notes

- This is a simplified educational demonstration prepared as a starting template for the class activity.
- User Service:
  - Implemented in Node.js + Express.
  - Uses in-memory storage for users to keep the demo lightweight. Production should use MySQL as required.
  - Passwords are stored in plain text for demo only — use hashing (bcrypt) in real projects.
- Catalog Service:
  - Implemented in Go and stores data in a local JSON file (books.json).
  - For production, switch to a NoSQL DB like MongoDB.
- CI/CD:
  - Each microservice contains a GitHub Actions `ci.yml` that runs tests and builds a Docker image.
  - CD step (deploy) is left as a Docker Compose deploy; the CI files include a docker build step. Instructors/students can wire these to Docker Hub / registry and add deployment steps.
- Tests:
  - Basic unit/integration tests are included for both services.
- Limitations:
  - No authentication tokens/JWT implemented (kept simple).
  - No persistent relational DB in the user service (mysql not configured).
  - No centralized monitoring; only local docker-compose run is illustrated.
