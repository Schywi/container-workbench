# Build the k6 binary with the extension
FROM grafana/k6:latest-with-browser

COPY . /scripts/script.js
## COPY --from=builder /k6 /usr/bin/k6
## "/usr/bin/k6/script.js"
# The path to the script needs to be mounted or provided, ensure it's accessible
ENTRYPOINT ["k6", "run", "/scripts/script.js"]