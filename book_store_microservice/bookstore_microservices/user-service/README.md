# User Service (Node.js + Express)

Simple demo user service implementing:
- Signup: POST /signup
- Login: POST /login
- Get profile: GET /users/:id
- Update profile: PUT /users/:id
- Reset password: POST /users/:id/reset-password

Notes:
- This demo uses in-memory storage (array). Swap with MySQL for production.
- Passwords are stored in plain text for simplicity in this educational demo — **do not** do this in real apps.

To run:
- `npm install`
- `npm start` (listens on port 3001)
