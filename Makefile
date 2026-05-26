.PHONY: all server email-watcher clean run

all: server email-watcher

server:
	cd server && go build -o ../bin/travel-server .

email-watcher:
	cd email-watcher && go build -o ../bin/email-watcher .

clean:
	rm -rf bin/

run: all
	./bin/travel-server
