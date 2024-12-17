FROM scylladb/scylla:5.2

ADD ./ssl /tmp/scylla/ssl
RUN cat /tmp/scylla/ssl/config.yaml >> /etc/scylla/scylla.yaml
RUN mkdir -p /root/.cassandra && cat /tmp/scylla/ssl/cqlshrc >> /root/.cassandra/cqlshrc
RUN rm -r /tmp/scylla/ssl
