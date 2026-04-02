const express = require('express');
const app = express();

// Clean routes - no conflicts
app.get('/users', listUsers);
app.post('/users', createUser);
app.get('/users/:id', getUser);
app.put('/users/:id', updateUser);
app.delete('/users/:id', deleteUser);

app.get('/products', listProducts);
app.post('/products', createProduct);
app.get('/products/:id', getProduct);
