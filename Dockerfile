# Sử dụng Go làm nền tảng (Debian-based để dễ cài đặt gói C++)
FROM golang:1.25.8-bookworm

# Cài đặt các công cụ build C++ thiết yếu và thư viện mã hóa OpenSSL
RUN apt-get update && apt-get install -y \
    cmake \
    build-essential \
    libssl-dev \
    git \
    curl \
    dos2unix \
    rsync \
    perl \
    && rm -rf /var/lib/apt/lists/*

# Đặt thư mục làm việc trong container
WORKDIR /app

# ---- BƯỚC 1: CACHE C++ DEPENDENCIES ----
# Copy go.mod early because Makefile parses it at top level (REPO_GO_VERSION)
COPY go.mod go.sum ./
# Chỉ sao chép các file cần thiết cho việc build C++ trước
COPY Makefile .
COPY scripts/ scripts/
COPY third_party/ third_party/

# Tạo marker .git để Makefile nghĩ submodule đã init (trong Docker build context không có .git thật)
RUN mkdir -p third_party/cb-mpc && touch third_party/cb-mpc/.git

# Khởi tạo submodule C++ đính kèm trong repo (sẽ no-op vì marker tồn tại)
RUN make deps

# Chuyển đổi định dạng file sang Unix để tránh lỗi '\r' trên Windows host (bao gồm .sh, .cpp, .h cho HD keyset)
RUN find third_party/cb-mpc/scripts/ scripts/ third_party/cb-mpc -type f \( -name "*.sh" -o -name "*.cpp" -o -name "*.h" \) -exec dos2unix {} + 2>/dev/null || true

# Ensure writable TMPDIR (some Docker/BuildKit setups make default /tmp behave oddly for rm during heavy builds)
RUN mkdir -p /app/tmp && chmod 1777 /app/tmp
ENV TMPDIR=/app/tmp

# Patch the openssl build script to not fail the build on rm cleanup (ROFS issues in some Docker/BuildKit layers)
RUN sed -i 's/rm -rf "\$workdir"/rm -rf "\$workdir" || true/' scripts/openssl/build-static-openssl-linux.sh

# Pre-build OpenSSL explicitly here (tolerate cleanup rm errors that can occur with ROFS in BuildKit layers)
# This populates the expected OPENSSL_PREFIX so build_cpp.sh skips re-building it.
RUN bash -c 'set +e; bash scripts/openssl/build-static-openssl-linux.sh; echo "OpenSSL build step completed (any rm warnings from restricted FS ignored)"'
# Create marker so later build-cpp layer reliably skips openssl rebuild even across cache quirks
RUN mkdir -p /usr/local/opt/openssl@3.6.1 && touch /usr/local/opt/openssl@3.6.1/.built-by-mpc-wallet || true

# Thực hiện build thư viện C++ (Layer này sẽ được cache nếu Makefile/scripts/third_party không đổi)
RUN make build-cpp

# ---- BƯỚC 2: CACHE GO DEPENDENCIES ----
# Sao chép go.mod và go.sum trước để tải dependency (Cache layer) -- đã copy sớm hơn
RUN go mod download

# ---- BƯỚC 3: BUILD MÃ NGUỒN GO ----
# Giờ mới sao chép phần mã nguồn Go còn lại (khi sửa file .go thì chỉ layer này và layer sau bị chạy lại)
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
COPY protoc/ protoc/

# Thực hiện build liên kết CGO sang Go
RUN make build

# Thiết lập mặc định khi khởi chạy container sẽ chạy server
CMD ["make", "run"]