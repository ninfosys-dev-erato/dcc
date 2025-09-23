#!/bin/bash

# Generate self-signed certificates for local development
CERTS_DIR="./traefik/certs"
DOMAIN="dcc.local"

mkdir -p "$CERTS_DIR"

# Generate private key
openssl genrsa -out "$CERTS_DIR/$DOMAIN.key" 2048

# Generate certificate signing request
cat > "$CERTS_DIR/$DOMAIN.conf" <<EOF
[req]
distinguished_name = req_distinguished_name
req_extensions = v3_req
prompt = no

[req_distinguished_name]
C = US
ST = California
L = San Francisco
O = DCC Local Development
CN = $DOMAIN

[v3_req]
keyUsage = keyEncipherment, dataEncipherment
extendedKeyUsage = serverAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = $DOMAIN
DNS.2 = *.$DOMAIN
DNS.3 = auth.$DOMAIN
DNS.4 = api.$DOMAIN
DNS.5 = traefik.$DOMAIN
DNS.6 = public.$DOMAIN
DNS.7 = secure.$DOMAIN
DNS.8 = localhost
IP.1 = 127.0.0.1
EOF

# Generate certificate
openssl req -new -x509 -key "$CERTS_DIR/$DOMAIN.key" -out "$CERTS_DIR/$DOMAIN.crt" -days 365 -config "$CERTS_DIR/$DOMAIN.conf" -extensions v3_req

# Set permissions
chmod 600 "$CERTS_DIR/$DOMAIN.key"
chmod 644 "$CERTS_DIR/$DOMAIN.crt"

echo "✅ Certificates generated successfully!"
echo "📂 Location: $CERTS_DIR"
echo "🔒 Certificate: $DOMAIN.crt"
echo "🗝️  Private Key: $DOMAIN.key"
echo ""
echo "⚠️  Don't forget to add these domains to your /etc/hosts file:"
echo "127.0.0.1 $DOMAIN"
echo "127.0.0.1 auth.$DOMAIN"
echo "127.0.0.1 api.$DOMAIN"
echo "127.0.0.1 traefik.$DOMAIN"
echo "127.0.0.1 public.$DOMAIN"
echo "127.0.0.1 secure.$DOMAIN"