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
    && rm -rf /var/lib/apt/lists/*

# Đặt thư mục làm việc trong container
WORKDIR /app

# ---- BƯỚC 1: CACHE C++ DEPENDENCIES ----
# Chỉ sao chép các file cần thiết cho việc build C++ trước
COPY Makefile .
COPY scripts/ scripts/
COPY third_party/ third_party/

# Khởi tạo submodule C++ đính kèm trong repo
RUN make deps

# Chuyển đổi định dạng file script sang Unix (tránh lỗi '\r' trên Windows)
RUN find third_party/cb-mpc/scripts/ scripts/ -type f -name "*.sh" -exec dos2unix {} +

# Thực hiện build thư viện C++ (Layer này sẽ được cache nếu Makefile/scripts/third_party không đổi)
RUN make build-cpp

# ---- BƯỚC 2: CACHE GO DEPENDENCIES ----
# Sao chép go.mod và go.sum trước để tải dependency (Cache layer)
COPY go.mod go.sum ./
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