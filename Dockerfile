# 多阶段构建：静态编译，scratch 运行，无 shell、最小攻击面。
# GOLANG_IMAGE 可经 --build-arg 覆盖为固定摘要引用。
ARG GOLANG_IMAGE=golang:1.27.2-alpine3.24
FROM ${GOLANG_IMAGE} AS build
ARG GOPROXY_URL=https://proxy.golang.org,direct
# 构建身份由 CI 经 -ldflags -X 注入；本地缺省为 dev。
ARG APP_ID=freshman-request-mocking
ARG SOURCE_SHA=dev
ARG BUILD_ID=dev
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN GOPROXY=${GOPROXY_URL} go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w \
    -X requestmocking/internal/version.appID=${APP_ID} \
    -X requestmocking/internal/version.sourceSHA=${SOURCE_SHA} \
    -X requestmocking/internal/version.buildID=${BUILD_ID}" -o /out/server ./cmd/server

FROM scratch
COPY --from=build /out/server /server
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/server"]
