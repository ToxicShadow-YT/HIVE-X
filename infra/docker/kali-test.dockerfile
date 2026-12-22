FROM kalilinux/kali-rolling

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update \
    && apt-get install -y --no-install-recommends bash ca-certificates curl nmap netcat-openbsd openssh-client python3 \
    && rm -rf /var/lib/apt/lists/*

COPY testing/kali/smoke.sh /opt/hive-tests/smoke.sh
RUN chmod 0555 /opt/hive-tests/smoke.sh

USER 65534:65534
WORKDIR /tmp
CMD ["sleep", "infinity"]
