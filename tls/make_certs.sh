#!/usr/bin/env bash

set -ex

WORK_DIR=$1
WORK_DIR=${WORK_DIR:=`pwd`}

if [ ${WORK_DIR: -1} = "/" ]; then
	WORK_DIR=${WORK_DIR:0:-1}
fi

GEN_PATH=$WORK_DIR/certs
ROOT_NAME=$GEN_PATH/rootCA

function gen_rootCA () {
	# Генерация приватного ключа корневого сертификата
	openssl genrsa -out $GEN_PATH/rootCA.key 2048

	cat > $WORK_DIR/ca.cfg << ENDL
[ req ]
default_bits = 4096
default_keyfile = rootCA.key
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
	# Генерация корневого самоподписанного сертификата, используя файл конфига
	openssl req -x509 -new -key $ROOT_NAME.key -days 3650 -config $WORK_DIR/ca.cfg -out $ROOT_NAME.pem
	rm $WORK_DIR/ca.cfg
}

function gen_service_cert() {
	SRV_NAME=$1
	IP_ADDR=$2

	FILE_NAME=$GEN_PATH/${SRV_NAME}

	# Генерация приватного ключа
	openssl genrsa -out $FILE_NAME.key 2048

	cat > $WORK_DIR/srv.cfg << ENDL
[ req ]
default_bits = 4096
default_keyfile = $SRV_NAME.key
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
	# Генерация запроса на сертификат
	openssl req -new -key $FILE_NAME.key -config $WORK_DIR/srv.cfg -out $FILE_NAME.csr

	SAN="subjectAltName = DNS.1:${SRV_NAME},DNS.2:localhost"
	if [ -n "$IP_ADDR" ]; then
		SAN="${SAN},IP.1:$IP_ADDR"
	fi
	echo $SAN > $WORK_DIR/extfile

	# Генерация сертификата, подписанного корневым, с использованием файла расширений (для перечисления DNS, IP)
	openssl x509 -req -in $FILE_NAME.csr -CA $ROOT_NAME.pem -CAkey $ROOT_NAME.key -CAcreateserial -out $FILE_NAME.crt -days 3650 -extfile $WORK_DIR/extfile

	rm $WORK_DIR/srv.cfg $FILE_NAME.csr $WORK_DIR/extfile
}

mkdir -p $GEN_PATH

gen_rootCA

gen_service_cert 'gateway' '10.5.0.3'
gen_service_cert 'authenticator' '10.5.0.4'
gen_service_cert 'addrbook' '10.5.0.5'
gen_service_cert 'events_log' '10.5.0.6'
