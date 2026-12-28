// Copyright Envoy AI Gateway Authors
// SPDX-License-Identifier: Apache-2.0
// The full text of the Apache license is available in the LICENSE file at
// the root of the repo.

package translator

import (
	"cmp"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/envoyproxy/ai-gateway/internal/apischema/openai"
	"github.com/envoyproxy/ai-gateway/internal/internalapi"
)

// NewImageEditOpenAIToOpenAITranslator implements [Factory] for OpenAI to OpenAI image edit translation.
func NewImageEditOpenAIToOpenAITranslator(apiVersion string, modelNameOverride internalapi.ModelNameOverride) OpenAIImageGenerationTranslator {
	return &openAIToOpenAIImageEditTranslator{
		openAIToOpenAIImageGenerationTranslator: openAIToOpenAIImageGenerationTranslator{
			modelNameOverride: modelNameOverride,
			path:              path.Join("/", apiVersion, "images/edits"),
		},
	}
}

// openAIToOpenAIImageEditTranslator implements [ImageGenerationTranslator] for /v1/images/edits. The response
// of an edit is the one of a generation, so everything but the request is the image generation translator's;
// the request is a multipart form with the source images, or JSON with them by URL or file id.
type openAIToOpenAIImageEditTranslator struct {
	openAIToOpenAIImageGenerationTranslator
	contentType string
}

// RequestBody implements [ImageGenerationTranslator.RequestBody].
func (o *openAIToOpenAIImageEditTranslator) RequestBody(original []byte, p *openai.ImageGenerationRequest, forceBodyMutation bool) (
	newHeaders []internalapi.Header, newBody []byte, err error,
) {
	if !strings.HasPrefix(strings.ToLower(o.contentType), "multipart/form-data") {
		return o.openAIToOpenAIImageGenerationTranslator.RequestBody(original, p, forceBodyMutation)
	}
	o.requestModel = cmp.Or(o.modelNameOverride, p.Model)
	if o.modelNameOverride != "" {
		var newContentType string
		newBody, newContentType, err = rewriteMultipartModel(original, o.contentType, o.modelNameOverride)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to rewrite multipart model: %w", err)
		}
		newHeaders = append(newHeaders, internalapi.Header{contentTypeHeaderName, newContentType})
	}
	newBody = forceOriginalBodyIfEmpty(forceBodyMutation, newBody, original)
	newHeaders = append(newHeaders, internalapi.Header{pathHeaderName, o.path})
	if len(newBody) > 0 {
		newHeaders = append(newHeaders, internalapi.Header{contentLengthHeaderName, strconv.Itoa(len(newBody))})
	}
	return
}

// SetContentType implements [ContentTypeSetter]: the request's content type, which a multipart model rewrite needs.
func (o *openAIToOpenAIImageEditTranslator) SetContentType(ct string) {
	o.contentType = ct
}
