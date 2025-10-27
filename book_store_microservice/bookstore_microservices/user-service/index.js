const express = require('express');
const bodyParser = require('body-parser');
const { v4: uuidv4 } = require('uuid');

const app = express();
app.use(bodyParser.json());

// In-memory user store (for demo). Replace with MySQL in production.
const users = [];

// Sign up
app.post('/signup', (req, res) => {
  const { name, email, password } = req.body;
  if (!email || !password) return res.status(400).json({error: 'email and password required'});
  if (users.find(u=>u.email===email)) return res.status(409).json({error: 'user exists'});
  const user = { id: uuidv4(), name: name||'', email, password, createdAt: new Date().toISOString() };
  users.push(user);
  const response = {...user}; delete response.password;
  res.status(201).json(response);
});

// Login (simple)
app.post('/login', (req, res) => {
  const { email, password } = req.body;
  const user = users.find(u=>u.email===email && u.password===password);
  if (!user) return res.status(401).json({error:'invalid credentials'});
  const response = {...user}; delete response.password;
  res.json(response);
});

// Get profile
app.get('/users/:id', (req, res) => {
  const user = users.find(u=>u.id===req.params.id);
  if (!user) return res.status(404).json({error:'not found'});
  const response = {...user}; delete response.password;
  res.json(response);
});

// Update profile
app.put('/users/:id', (req, res) => {
  const user = users.find(u=>u.id===req.params.id);
  if (!user) return res.status(404).json({error:'not found'});
  const { name, email } = req.body;
  if (email) user.email = email;
  if (name) user.name = name;
  const response = {...user}; delete response.password;
  res.json(response);
});

// Password reset (very simplified)
app.post('/users/:id/reset-password', (req, res) => {
  const user = users.find(u=>u.id===req.params.id);
  if (!user) return res.status(404).json({error:'not found'});
  const { newPassword } = req.body;
  if (!newPassword) return res.status(400).json({error:'newPassword required'});
  user.password = newPassword;
  res.json({message:'password updated'});
});

const port = process.env.PORT || 3001;
app.listen(port, ()=>console.log('User service running on', port));

module.exports = app; // for tests
