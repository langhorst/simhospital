# Copyright 2020 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Build stage: compile a static simulator binary.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/simulator ./cmd/simulator

# Runtime stage: the binary plus its default configs and dashboard files.
# The layout matches the old Bazel image, so "docker run IMAGE health/simulator"
# still works from the root directory.
FROM alpine:3
COPY --from=build /out/simulator /health/simulator
COPY configs /health/configs
COPY web/static /health/web/static
RUN mkdir -p /web \
    && ln -s /health/configs /configs \
    && ln -s /health/web/static /web/static
WORKDIR /
EXPOSE 8000
CMD ["health/simulator"]
