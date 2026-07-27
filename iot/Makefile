.PHONY: setup test run clean

BE=elixir/sensor_app

setup:
	cd $(BE) && mix deps.get

test:
	cd $(BE) && mix test

run:
	cd $(BE) && mix phx.server

sim:
	cd $(BE) && mix simulate

stream:
	cd $(BE) && mix simulate --stream 100

iex:
	cd $(BE) && iex -S mix phx.server

clean:
	cd $(BE) && mix clean
	rm -rf $(BE)/_build $(BE)/deps firmware/_build firmware/deps

format:
	cd $(BE) && mix format

help:
	@echo "make setup   Install deps (one time)"
	@echo "make test    Run tests"
	@echo "make run     Start server on :4000"
	@echo "make clean   Remove build artifacts"
