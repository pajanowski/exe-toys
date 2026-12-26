# BINS  := $(notdir $(wildcard cmd/*))
PLUGS := $(notdir $(wildcard plugins/*))

# all: $(PLUG)

$(PLUGS):
	go build -buildmode=plugin -o build/$@.so ./plugins/$@
	go run .
