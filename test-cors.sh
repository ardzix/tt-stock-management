#!/bin/bash

echo "Testing CORS preflight (OPTIONS request)..."
curl -i -X OPTIONS \
  'http://localhost:9000/api/v1/auth/login' \
  -H 'Origin: http://localhost:3000' \
  -H 'Access-Control-Request-Method: POST' \
  -H 'Access-Control-Request-Headers: content-type'

echo -e "\n\n================================\n"
echo "Testing actual POST request..."
curl -i -X POST \
  'http://localhost:9000/api/v1/auth/login' \
  -H 'Origin: http://localhost:3000' \
  -H 'Content-Type: application/json' \
  -d '{
  "email": "test@example.com",
  "password": "test123"
}'

