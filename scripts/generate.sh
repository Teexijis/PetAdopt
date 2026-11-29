set -e
cd "$(dirname "$0")/.." || exit

# account сервис
mkdir -p ./account/internal/pb/account_api
mkdir -p ./account/internal/pb/swagger
# grpc
protoc -I ./api \
  --go_out=./account/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./account/internal/pb --go-grpc_opt=paths=source_relative \
  ./api/account_api/account.proto

# grpc-gateway
protoc -I ./api \
  --grpc-gateway_out=./account/internal/pb --grpc-gateway_opt=paths=source_relative \
  ./api/account_api/account.proto

# swagger
protoc -I ./api \
  --openapiv2_out=./account/internal/pb/swagger \
  ./api/account_api/account.proto


# adoption сервис
mkdir -p ./adoption/internal/pb/adoption_api
mkdir -p ./adoption/internal/pb/models
mkdir -p ./adoption/internal/pb/swagger

# grpc
protoc -I ./api \
  --go_out=./adoption/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./adoption/internal/pb --go-grpc_opt=paths=source_relative \
  ./api/adoption_api/adoption.proto ./api/models/animal.proto \
  ./api/models/adoption_request.proto ./api/models/stats.proto

# grpc-gateway
protoc -I ./api \
  --grpc-gateway_out=./adoption/internal/pb --grpc-gateway_opt=paths=source_relative \
  ./api/adoption_api/adoption.proto

# swagger
protoc -I ./api \
  --openapiv2_out=./adoption/internal/pb/swagger \
  ./api/adoption_api/adoption.proto