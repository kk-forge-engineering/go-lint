module example.com/repo/api

go 1.26.0

require example.com/repo/api/features/logger v0.0.0

replace example.com/repo/api/features/logger => ../../packages/logger
