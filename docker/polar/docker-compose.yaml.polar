version: "3.8"

services:
  bitcoind:
    image: polarlightning/bitcoind:29.0
    container_name: bitcoind-regtest
    command:
      - "-regtest=1"
      - "-rpcbind=0.0.0.0"
      - "-rpcallowip=0.0.0.0/0"
      - "-rpcuser=polar"
      - "-rpcpassword=polar"
      - "-txindex=1"
      - "-fallbackfee=0.0002"
      - "-port=18444"                  # P2P port for regtest
      - "-rpcport=18443"               # RPC port
    ports:
      - "18443:18443"                # RPC
      - "18444:18444"                # P2P
    volumes:
      - bitcoind-data:/data
    healthcheck:
      test: ["CMD", "bitcoin-cli", "-regtest", "-rpcuser=polar", "-rpcpassword=polar", "getblockchaininfo"]
      interval: 5s
      retries: 10

  lnd:
    image: polarlightning/lnd:0.19.1-beta
    container_name: lnd-regtest
    depends_on:
      bitcoind:
        condition: service_healthy
    command:
      - "--bitcoin.active"
      - "--bitcoin.regtest"
      - "--bitcoin.node=bitcoind"
      - "--bitcoind.rpchost=bitcoind:18443"
      - "--bitcoind.rpcuser=polar"
      - "--bitcoind.rpcpass=polar"
      - "--bitcoind.zmqpubrawblock=tcp://bitcoind:28332"
      - "--bitcoind.zmqpubrawtx=tcp://bitcoind:28333"
      - "--listen=0.0.0.0:9735"
      - "--restlisten=0.0.0.0:8080"
      - "--rpclisten=0.0.0.0:10009"
      - "--rpccert=/data/tls.cert"
      - "--rpckey=/data/tls.key"
    ports:
      - "9735:9735"     # Lightning P2P
      - "8080:8080"     # REST API
      - "10009:10009"   # gRPC / RPC
    volumes:
      - lnd-data:/data
    environment:
      - LND_WALLET_PASSWORD=polar

  lnd-init:
    image: polarlightning/lnd:0.19.1-beta
    container_name: lnd-init
    depends_on:
      bitcoind:
        condition: service_healthy
    command:
      - "sh"
      - "-c"
      - |
        # Wait for bitcoind RPC to be ready, then create wallet
        until bitcoin-cli -regtest -rpcuser=polar -rpcpassword=polar -rpcconnect=bitcoind getblockcount; do
          echo "Waiting for bitcoind..."
          sleep 1
        done
        # Mine some blocks to fund LND
        bitcoin-cli -regtest -rpcuser=polar -rpcpassword=polar -rpcconnect=bitcoind generatetoaddress 101 "$(bitcoin-cli -regtest -rpcuser=polar -rpcpassword=polar -rpcconnect=bitcoind getnewaddress)"
        # Create LND wallet
        lncli --network=regtest --rpcserver lnd-regtest:10009 create
        # Unlock wallet (you might need to set the right flags or use seed)
        lncli --network=regtest --rpcserver lnd-regtest:10009 unlock --wallet_password=polar
        # Keep running so container doesn't exit
        tail -f /dev/null
    volumes:
      - lnd-data:/data

volumes:
  bitcoind-data:
  lnd-data:
