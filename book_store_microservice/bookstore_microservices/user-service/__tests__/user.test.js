const request = require('supertest');
const app = require('../index');

describe('User Service', ()=> {
  it('signs up, logs in, and fetches profile', async ()=> {
    const signup = await request(app).post('/signup').send({email:'test@example.com', password:'secret', name:'Test'});
    expect(signup.status).toBe(201);
    const user = signup.body;
    const login = await request(app).post('/login').send({email:'test@example.com', password:'secret'});
    expect(login.status).toBe(200);
    const profile = await request(app).get('/users/' + user.id);
    expect(profile.status).toBe(200);
    expect(profile.body.email).toBe('test@example.com');
  }, 10000);
});
