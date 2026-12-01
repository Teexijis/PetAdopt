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
  ./api/models/adoption_request.proto ./api/models/stats.proto \
  ./api/models/user_profile.proto

# grpc-gateway
protoc -I ./api \
  --grpc-gateway_out=./adoption/internal/pb --grpc-gateway_opt=paths=source_relative \
  ./api/adoption_api/adoption.proto

# swagger
protoc -I ./api \
  --openapiv2_out=./adoption/internal/pb/swagger \
  ./api/adoption_api/adoption.proto


# grpc-клиент для account сервиса
mkdir -p ./account/internal/pb/adoption_api
mkdir -p ./account/internal/pb/models
protoc -I ./api \
  --go_out=./account/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./account/internal/pb --go-grpc_opt=paths=source_relative \
  --go_opt=Madoption_api/adoption.proto=github.com/Teexijis/PetAdopt/account/internal/pb/adoption_api \
  --go_opt=Mmodels/animal.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go_opt=Mmodels/adoption_request.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go_opt=Mmodels/stats.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go-grpc_opt=Madoption_api/adoption.proto=github.com/Teexijis/PetAdopt/account/internal/pb/adoption_api \
  --go-grpc_opt=Mmodels/animal.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go-grpc_opt=Mmodels/adoption_request.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go-grpc_opt=Mmodels/stats.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go_opt=Mmodels/user_profile.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  --go-grpc_opt=Mmodels/user_profile.proto=github.com/Teexijis/PetAdopt/account/internal/pb/models \
  ./api/adoption_api/adoption.proto ./api/models/animal.proto \
  ./api/models/adoption_request.proto ./api/models/stats.proto ./api/models/user_profile.proto


# rpc-клиент для adoption сервиса
mkdir -p ./adoption/internal/pb/account_api
protoc -I ./api \
  --go_out=./adoption/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./adoption/internal/pb --go-grpc_opt=paths=source_relative \
  --go_opt=Maccount_api/account.proto=github.com/Teexijis/PetAdopt/adoption/internal/pb/account_api \
  --go-grpc_opt=Maccount_api/account.proto=github.com/Teexijis/PetAdopt/adoption/internal/pb/account_api \
  ./api/account_api/account.proto


# notification сервис
mkdir -p ./notification/internal/pb/notification_api
mkdir -p ./notification/internal/pb/swagger

# grpc
protoc -I ./api \
  --go_out=./notification/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./notification/internal/pb --go-grpc_opt=paths=source_relative \
  ./api/notification_api/notification.proto

# grpc-gateway
protoc -I ./api \
  --grpc-gateway_out=./notification/internal/pb --grpc-gateway_opt=paths=source_relative \
  ./api/notification_api/notification.proto

# swagger
protoc -I ./api \
  --openapiv2_out=./notification/internal/pb/swagger \
  ./api/notification_api/notification.proto


# grpc-клиент для notification сервиса
mkdir -p ./notification/internal/pb/account_api

protoc -I ./api \
  --go_out=./notification/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./notification/internal/pb --go-grpc_opt=paths=source_relative \
  --go_opt=Maccount_api/account.proto=github.com/Teexijis/PetAdopt/notification/internal/pb/account_api \
  --go-grpc_opt=Maccount_api/account.proto=github.com/Teexijis/PetAdopt/notification/internal/pb/account_api \
  ./api/account_api/account.proto