package trace

import (
	"github.com/tomatopunk/kernel-trace/pkg/global"
	"go.opentelemetry.io/otel/trace"
)

type SpanInput struct {
	Type              EventType      `json:"type"`
	Flags             uint8          `json:"-"`
	Method            string         `json:"-"`
	Path              string         `json:"-"`
	Route             string         `json:"-"`
	Peer              string         `json:"peer"`
	PeerPort          int            `json:"peerPort,string"`
	Host              string         `json:"host"`
	HostPort          int            `json:"hostPort,string"`
	Status            int            `json:"-"`
	ResponseLength    int64          `json:"-"`
	ContentLength     int64          `json:"-"`
	RequestStart      int64          `json:"-"`
	Start             int64          `json:"-"`
	End               int64          `json:"-"`
	Service           global.Attrs  `json:"-"`
	TraceID           trace.TraceID  `json:"traceID"`
	SpanID            trace.SpanID   `json:"spanID"`
	ParentSpanID      trace.SpanID   `json:"parentSpanID"`
	TraceFlags        uint8          `json:"traceFlags,string"`
	Pid               PidInfo        `json:"-"`
	PeerName          string         `json:"peerName"`
	HostName          string         `json:"hostName"`
	OtherNamespace    string         `json:"-"`
	OtherK8SNamespace string         `json:"-"`
	Statement         string         `json:"-"`
	SubType           int            `json:"-"`
	DBError           DBError        `json:"-"`
	DBNamespace       string         `json:"-"`
	DBSystem          string         `json:"-"`
	SQLCommand        string         `json:"-"`
	SQLError          *SQLError      `json:"-"`
	MessagingInfo     *MessagingInfo `json:"-"`

	// RequestHeaders stores extracted HTTP request headers based on enrichment rules.
	// Keys are canonical header names, values are all header values (possibly obfuscated).
	RequestHeaders map[string][]string `json:"requestHeaders,omitempty"`
	// ResponseHeaders stores extracted HTTP response headers based on enrichment rules.
	ResponseHeaders map[string][]string `json:"responseHeaders,omitempty"`

	// OverrideTraceName is set under some conditions, like spanmetrics reaching the maximum
	// cardinality for trace names.
	OverrideTraceName string `json:"-"`
}

type MessagingInfo struct {
	Offset    int64 `json:"offset"`
	Partition int   `json:"partition"`
}
