const express = require('express');
const app = express();
const router = express.Router();

// User routes
app.get('/users', listUsers);
app.post('/users', createUser);
app.get('/users/:id', getUser);
app.put('/users/:id', updateUser);
app.delete('/users/:id', deleteUser);

// Conflicting routes
app.get('/users/:userId', getUserById);  // conflicts with /users/:id
app.get('/users/admin', getAdmin);       // shadowed by /users/:id

// Item routes on router
router.get('/items', listItems);
router.post('/items', createItem);
router.get('/items/:id', getItem);

// Duplicate route
router.get('/items/:id', getItemDuplicate);

// Middleware
app.use('/api', apiMiddleware);

// Nested params
app.get('/users/:userId/posts/:postId', getUserPost);
app.get('/users/:id/posts/:pid', getUserPostAlt);  // param conflict
