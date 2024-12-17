#!/usr/bin/env bash

set -ex

OUT_PATH=$1
OUT_PATH=${OUT_PATH:=`pwd`}

if [ ${OUT_PATH: -1} = "/" ]; then
	OUT_PATH=${OUT_PATH:0:-1}
fi

# To build a self-signed certificate chain, begin by creating a certificate configuration file:
cat > $OUT_PATH/db.cfg << ENDL
[ req ]
default_bits = 4096
default_keyfile = db.key
distinguished_name = req_distinguished_name
req_extensions = v3_req
prompt = no
[ req_distinguished_name ]
C = RU
ST = Moscow
L = Moscow
O = test
OU = test
emailAddress = postmaster@test
[v3_ca]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
[v3_req]
# Extensions to add to a certificate request
basicConstraints = CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
ENDL

openssl genrsa -out $OUT_PATH/cadb.key 4096

SAN="subjectAltName = DNS.1:localhost, DNS.2:scylla,DNS.3:postgres,IP.1:::1,IP.2:127.0.0.1,IP.3:10.5.0.4,IP.4:10.5.0.6"
openssl req -x509 -new -nodes --key $OUT_PATH/cadb.key -addext "$SAN" -days 3650 -config $OUT_PATH/db.cfg -out $OUT_PATH/cadb.pem

rm $OUT_PATH/db.cfg
