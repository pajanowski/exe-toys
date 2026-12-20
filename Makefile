# BINS  := $(notdir $(wildcard cmd/*))
PLUGS := $(notdir $(wildcard plugins/*))

$(PLUGS):
	go build -buildmode=plugin -o build/$@.so ./plugins/$@
