# ---- 1. frontend ----
FROM node:22-bookworm-slim AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# ---- 2. server ----
FROM golang:1.25-bookworm AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/sams-lms .

# ---- 3. runtime: the app + toolchains for the code runner ----
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates tzdata util-linux \
      python3 nodejs g++ openjdk-17-jdk-headless \
    && rm -rf /var/lib/apt/lists/*
COPY --from=server /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH \
    GOTOOLCHAIN=local
# Pre-warm the shared Go build cache so the first Go submission compiles fast.
RUN mkdir -p /tmp/lms-gocache && cd /tmp && printf 'package main\nimport ("bufio";"fmt";"os";"sort";"strings";"strconv";"math";"container/heap")\nvar _ = heap.Init\nvar _ = math.Max\nfunc main(){r:=bufio.NewReader(os.Stdin);_=r;s:=[]int{2,1};sort.Ints(s);fmt.Println(strings.Repeat("a",1),strconv.Itoa(s[0]))}\n' > warm.go \
    && GOCACHE=/tmp/lms-gocache GO111MODULE=off go build -o /dev/null warm.go && rm warm.go \
    && chmod -R 777 /tmp/lms-gocache
COPY --from=server /out/sams-lms /usr/local/bin/sams-lms
# Runs as root so the code runner can drop each submission to the unprivileged "nobody" user.
ENV PORT=8080
EXPOSE 8080
CMD ["sams-lms"]
