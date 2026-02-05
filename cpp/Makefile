# Build shared library for CGO
CXX = g++
CXXFLAGS = -std=c++17 -O3 -fPIC -Wall
LDFLAGS = -shared

LIB = libtransformer.so
SRC = transformer.cpp

all: $(LIB)

$(LIB): $(SRC)
	$(CXX) $(CXXFLAGS) $(LDFLAGS) -o $@ $<

clean:
	rm -f $(LIB) *.o

.PHONY: all clean
