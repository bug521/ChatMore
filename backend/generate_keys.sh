#!/bin/bash

echo "生成JWT密钥对..."

# 生成Access Token密钥对
openssl genpkey -algorithm RSA -out access_private.pem -pkcs8 -pkeyopt rsa_keygen_bits:2048
openssl rsa -pubout -in access_private.pem -out access_public.pem

# 生成Refresh Token密钥对
openssl genpkey -algorithm RSA -out refresh_private.pem -pkcs8 -pkeyopt rsa_keygen_bits:2048
openssl rsa -pubout -in refresh_private.pem -out refresh_public.pem

# 读取密钥内容
ACCESS_PRIVATE=$(cat access_private.pem | tr '\n' '\\' | sed 's/\\$//g' | sed 's/\\n/\n/g')
ACCESS_PUBLIC=$(cat access_public.pem | tr '\n' '\\' | sed 's/\\$//g' | sed 's/\\n/\n/g')
REFRESH_PRIVATE=$(cat refresh_private.pem | tr '\n' '\\' | sed 's/\\$//g' | sed 's/\\n/\n/g')
REFRESH_PUBLIC=$(cat refresh_public.pem | tr '\n' '\\' | sed 's/\\$//g' | sed 's/\\n/\n/g')

# 生成.env文件
cat > .env << EOF
PORT=8080
ENVIRONMENT=development

MYSQL_DSN=chatmore:chatmore123@tcp(mysql:3306)/chatmore?parseTime=true

JWT_ALG=RS256
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=336h
JWT_STREAM_TTL=60s

JWT_PRIVATE_KEY=${ACCESS_PRIVATE}
JWT_PUBLIC_KEY=${ACCESS_PUBLIC}
JWT_REFRESH_PRIVATE_KEY=${REFRESH_PRIVATE}
JWT_REFRESH_PUBLIC_KEY=${REFRESH_PUBLIC}

CORS_ALLOWED_ORIGINS=["http://localhost:3000","http://localhost:5173"]

AUTH_ALLOW_SELF_REGISTER=false

BCRYPT_COST=12

COOKIE_SECURE=false
COOKIE_SAMESITE=Lax

PROVIDER_REQUEST_TIMEOUT_MS=60000
PROVIDER_MAX_RETRIES=3
EOF

echo "密钥生成完成，已创建.env文件"

# 创建.env.template文件
cat > .env.template << EOF
PORT=8080
ENVIRONMENT=development

MYSQL_DSN=chatmore:chatmore123@tcp(mysql:3306)/chatmore?parseTime=true

JWT_ALG=RS256
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=336h
JWT_STREAM_TTL=60s

JWT_PRIVATE_KEY=-----BEGIN RSA PRIVATE KEY-----
YOUR_PRIVATE_KEY_HERE
-----END RSA PRIVATE KEY-----
JWT_PUBLIC_KEY=-----BEGIN PUBLIC KEY-----
YOUR_PUBLIC_KEY_HERE
-----END PUBLIC KEY-----
JWT_REFRESH_PRIVATE_KEY=-----BEGIN RSA PRIVATE KEY-----
YOUR_REFRESH_PRIVATE_KEY_HERE
-----END RSA PRIVATE KEY-----
JWT_REFRESH_PUBLIC_KEY=-----BEGIN PUBLIC KEY-----
YOUR_REFRESH_PUBLIC_KEY_HERE
-----END PUBLIC KEY-----

CORS_ALLOWED_ORIGINS=["http://localhost:3000","http://localhost:5173"]

AUTH_ALLOW_SELF_REGISTER=false

BCRYPT_COST=12

COOKIE_SECURE=false
COOKIE_SAMESITE=Lax

PROVIDER_REQUEST_TIMEOUT_MS=60000
PROVIDER_MAX_RETRIES=3
EOF

echo "已创建.env.template文件"

# 清理临时文件
rm access_private.pem access_public.pem refresh_private.pem refresh_public.pem
