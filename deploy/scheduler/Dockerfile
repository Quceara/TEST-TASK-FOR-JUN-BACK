FROM alpine:3.21

ARG SUPERCRONIC_VERSION=v0.2.44

RUN apk add --no-cache curl ca-certificates wget \
	&& wget -qO /usr/local/bin/supercronic "https://github.com/aptible/supercronic/releases/download/${SUPERCRONIC_VERSION}/supercronic-linux-amd64" \
	&& chmod +x /usr/local/bin/supercronic

COPY generate-tasks.sh /usr/local/bin/generate-tasks.sh
COPY entrypoint.sh /entrypoint.sh

RUN sed -i 's/\r$//' /entrypoint.sh /usr/local/bin/generate-tasks.sh \
	&& chmod +x /usr/local/bin/generate-tasks.sh /entrypoint.sh

ENV APP_URL=http://app:8080 \
	CRON_SCHEDULE="0 0 * * *" \
	RUN_ON_START=true

ENTRYPOINT ["/entrypoint.sh"]
