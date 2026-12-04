FROM nginx:1.27-alpine

# The image's welcome page isn't used: our nginx.conf doesn't include conf.d.
RUN rm -f /etc/nginx/conf.d/default.conf

# nginx.conf and upstreams.conf hold ${...} placeholders for values from
# server/.env. The image's entrypoint fills them in from the environment
# and writes the results to /etc/nginx when the container starts.
ENV NGINX_ENVSUBST_OUTPUT_DIR=/etc/nginx
COPY config/nginx.conf /etc/nginx/templates/nginx.conf.template
COPY config/upstreams.conf /etc/nginx/templates/upstreams.conf.template
COPY config/routes.conf /etc/nginx/routes.conf

HEALTHCHECK --interval=10s --timeout=3s CMD wget -qO- "http://127.0.0.1:${GATEWAY_PORT}/up" || exit 1
