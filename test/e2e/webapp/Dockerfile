# Build the k6 binary with the extension
FROM grafana/k6:master-with-browser
## image too big 600mb
WORKDIR /scripts
COPY . .

ENV K6_BROWSER_ENABLED=true
## COPY --from=builder /k6 /usr/bin/k6
## "/usr/bin/k6/script.js"
# The path to the script needs to be mounted or provided, ensure it's accessible
# ENTRYPOINT ["k6", "run", "/home/scripts/script.js"]
ENTRYPOINT ["sleep", "4800"]