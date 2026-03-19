package trace

type EventType uint8

// The following consts need to coincide with some C identifiers:
// EVENT_HTTP_REQUEST, EVENT_GRPC_REQUEST, EVENT_HTTP_CLIENT, EVENT_GRPC_CLIENT, EVENT_SQL_CLIENT
const (
	// EventTypeProcessAlive is an internal signal. It will be ignored by the metrics exporters.
	EventTypeProcessAlive EventType = iota
	EventTypeHTTP
	EventTypeGRPC
	EventTypeHTTPClient
	EventTypeGRPCClient
	EventTypeSQLClient
	EventTypeRedisClient
	EventTypeKafkaClient
	EventTypeMQTTClient
	EventTypeRedisServer
	EventTypeKafkaServer
	EventTypeMQTTServer
	EventTypeMongoClient
	EventTypeManualSpan
	EventTypeGPUCudaKernelLaunch
	EventTypeGPUCudaGraphLaunch
	EventTypeGPUCudaMalloc
	EventTypeGPUCudaMemcpy
	EventTypeFailedConnect
	EventTypeDNS
	EventTypeCouchbaseClient
	EventTypeSQLServer
)
