package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	log "github.com/sirupsen/logrus"
	"sigs.k8s.io/external-dns/endpoint"
	"sigs.k8s.io/external-dns/plan"

	"github.com/muhlba91/external-dns-provider-adguard/internal/adguard"
)

const (
	contentTypeHeader        = "Content-Type"
	contentTypePlaintext     = "text/plain; charset=utf-8"
	contentTypeOptionsHeader = "X-Content-Type-Options"
	contentTypeOptionsValue  = "nosniff"
	acceptHeader             = "Accept"
	varyHeader               = "Vary"
	logFieldRequestPath      = "requestPath"
	logFieldRequestMethod    = "requestMethod"
	logFieldError            = "error"
	maxRequestBodyBytes      = 16 << 20
)

// Webhook serves the ExternalDNS HTTP webhook endpoints.
type Webhook struct {
	provider adguard.Provider
}

// New creates a new Webhook backed by the given provider.
// provider: AdGuard Home DNS provider implementation.
func New(provider adguard.Provider) *Webhook {
	p := Webhook{provider: provider}
	return &p
}

func writePlainError(w http.ResponseWriter, r *http.Request, statusCode int, msg string) {
	w.Header().Set(contentTypeHeader, contentTypePlaintext)
	w.Header().Set(contentTypeOptionsHeader, contentTypeOptionsValue)
	w.WriteHeader(statusCode)
	if _, writeErr := fmt.Fprint(w, msg); writeErr != nil {
		requestLog(r).WithField(logFieldError, writeErr).Error("error writing error message to response writer")
	}
}

func (p *Webhook) contentTypeHeaderCheck(w http.ResponseWriter, r *http.Request) error {
	return p.headerCheck(true, w, r)
}

func (p *Webhook) acceptHeaderCheck(w http.ResponseWriter, r *http.Request) error {
	return p.headerCheck(false, w, r)
}

func (p *Webhook) headerCheck(isContentType bool, w http.ResponseWriter, r *http.Request) error {
	var header string
	statusCode := http.StatusNotAcceptable
	if isContentType {
		header = r.Header.Get(contentTypeHeader)
		statusCode = http.StatusUnsupportedMediaType
	} else {
		header = r.Header.Get(acceptHeader)
	}

	if len(header) == 0 {
		msg := "a content type"
		if !isContentType {
			msg = "an accept header"
		}
		err := fmt.Errorf("client must provide %s", msg)
		writePlainError(w, r, statusCode, err.Error())
		return err
	}

	// as we support only one media type version, we can ignore the returned value
	if _, err := checkAndGetMediaTypeHeaderValue(header); err != nil {
		msg := "client must provide a valid versioned media type in the "
		if isContentType {
			msg += "content type"
		} else {
			msg += "accept header"
		}

		wrappedErr := fmt.Errorf("%s: %w", msg, err)
		writePlainError(w, r, statusCode, wrappedErr.Error())
		return wrappedErr
	}

	return nil
}

// Live handles the process-only liveness request.
// w: HTTP response writer.
// r: Incoming HTTP request.
func (p *Webhook) Live(w http.ResponseWriter, r *http.Request) {
	requestLog(r).Debug("requesting livez")
	w.WriteHeader(http.StatusOK)
}

// Health handles the readiness probe request.
// w: HTTP response writer.
// r: Incoming HTTP request.
func (p *Webhook) Health(w http.ResponseWriter, r *http.Request) {
	requestLog(r).Debug("requesting healthz")
	if !p.provider.Health(r.Context()) {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Records handles the GET request returning managed endpoints.
// w: HTTP response writer.
// r: Incoming HTTP request.
func (p *Webhook) Records(w http.ResponseWriter, r *http.Request) {
	if err := p.acceptHeaderCheck(w, r); err != nil {
		requestLog(r).WithField(logFieldError, err).Error("accept header check failed")
		return
	}

	requestLog(r).Debug("requesting records")
	ctx := r.Context()
	records, err := p.provider.Records(ctx)
	if err != nil {
		requestLog(r).WithField(logFieldError, err).Error("error getting records")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	out, err := json.Marshal(records)
	if err != nil {
		requestLog(r).WithField(logFieldError, err).Error("error encoding records")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	requestLog(r).Debugf("returning records count: %d", len(records))
	w.Header().Set(contentTypeHeader, string(mediaTypeVersion1))
	w.Header().Set(varyHeader, acceptHeader)
	if _, writeErr := w.Write(out); writeErr != nil {
		requestLog(r).WithField(logFieldError, writeErr).Error("error writing records response")
	}
}

// ApplyChanges handles the POST request applying planned record changes.
// w: HTTP response writer.
// r: Incoming HTTP request.
func (p *Webhook) ApplyChanges(w http.ResponseWriter, r *http.Request) {
	if err := p.contentTypeHeaderCheck(w, r); err != nil {
		requestLog(r).WithField(logFieldError, err).Error("content type header check failed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var changes plan.Changes
	ctx := r.Context()
	if err := json.NewDecoder(r.Body).Decode(&changes); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			requestLog(r).WithField(logFieldError, err).Warn("request body too large")
			writePlainError(w, r, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		requestLog(r).WithField(logFieldError, err).Info("error decoding changes")
		writePlainError(w, r, http.StatusBadRequest, "invalid request body")
		return
	}

	requestLog(r).Debugf("requesting apply changes, create: %d, updateOld: %d, updateNew: %d, delete: %d",
		len(changes.Create), len(changes.UpdateOld), len(changes.UpdateNew), len(changes.Delete))
	if err := p.provider.ApplyChanges(ctx, &changes); err != nil {
		requestLog(r).WithField(logFieldError, err).Error("error applying changes")
		w.Header().Set(contentTypeHeader, contentTypePlaintext)
		w.Header().Set(contentTypeOptionsHeader, contentTypeOptionsValue)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdjustEndpoints handles the POST request adjusting endpoints before planning.
// w: HTTP response writer.
// r: Incoming HTTP request.
func (p *Webhook) AdjustEndpoints(w http.ResponseWriter, r *http.Request) {
	if err := p.contentTypeHeaderCheck(w, r); err != nil {
		requestLog(r).WithField(logFieldError, err).Error("content type header check failed")
		return
	}
	if err := p.acceptHeaderCheck(w, r); err != nil {
		requestLog(r).WithField(logFieldError, err).Error("accept header check failed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var endpoints []*endpoint.Endpoint
	if err := json.NewDecoder(r.Body).Decode(&endpoints); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			requestLog(r).WithField(logFieldError, err).Warn("request body too large")
			writePlainError(w, r, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		requestLog(r).WithField(logFieldError, err).Info("failed to decode request body")
		writePlainError(w, r, http.StatusBadRequest, "invalid request body")
		return
	}

	requestLog(r).Debugf("requesting adjust endpoints count: %d", len(endpoints))
	endpoints, err := p.provider.AdjustEndpoints(endpoints)
	if err != nil {
		requestLog(r).WithField(logFieldError, err).Error("error adjusting endpoints")
		w.Header().Set(contentTypeHeader, contentTypePlaintext)
		w.Header().Set(contentTypeOptionsHeader, contentTypeOptionsValue)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	out, err := json.Marshal(&endpoints)
	if err != nil {
		requestLog(r).WithField(logFieldError, err).Error("error encoding adjusted endpoints")
		w.Header().Set(contentTypeHeader, contentTypePlaintext)
		w.Header().Set(contentTypeOptionsHeader, contentTypeOptionsValue)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	requestLog(r).Debugf("return adjust endpoints response, resultEndpointCount: %d", len(endpoints))
	w.Header().Set(contentTypeHeader, string(mediaTypeVersion1))
	w.Header().Set(varyHeader, acceptHeader)
	if _, writeErr := w.Write(out); writeErr != nil {
		requestLog(r).WithField(logFieldError, writeErr).Error("error writing adjusted endpoints response")
	}
}

// Negotiate handles the get request for provider negotiation.
// w: HTTP response writer.
// r: Incoming HTTP request.
func (p *Webhook) Negotiate(w http.ResponseWriter, r *http.Request) {
	if err := p.acceptHeaderCheck(w, r); err != nil {
		requestLog(r).WithField(logFieldError, err).Error("accept header check failed")
		return
	}

	out, err := json.Marshal(p.provider.GetDomainFilter())
	if err != nil {
		requestLog(r).WithField(logFieldError, err).Error("failed to marshal domain filter")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set(contentTypeHeader, string(mediaTypeVersion1))
	w.Header().Set(varyHeader, acceptHeader)
	if _, writeErr := w.Write(out); writeErr != nil {
		requestLog(r).WithField(logFieldError, writeErr).Error("error writing negotiate response")
	}
}

func requestLog(r *http.Request) *log.Entry {
	return log.WithFields(log.Fields{logFieldRequestMethod: r.Method, logFieldRequestPath: r.URL.Path})
}
