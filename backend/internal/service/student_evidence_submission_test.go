package service

import (
	"path"
	"strings"
	"testing"
)

func TestEvidenceObjectKeyIsStableAndSafe(t *testing.T) {
	key := evidenceObjectKey(27, "../../student/proof", "image/jpeg")
	if !strings.HasPrefix(key, "evidence/27/") {
		t.Fatalf("object key escaped evidence directory: %q", key)
	}
	if strings.Contains(key, "..") || path.IsAbs(key) {
		t.Fatalf("object key is not safe: %q", key)
	}
	if !strings.HasSuffix(key, ".jpe") && !strings.HasSuffix(key, ".jpeg") && !strings.HasSuffix(key, ".jpg") {
		t.Fatalf("unexpected JPEG extension: %q", key)
	}
	if got := evidenceObjectKey(27, "../../student/proof", "image/jpeg"); got != key {
		t.Fatalf("object key must be stable: got %q, want %q", got, key)
	}
}

func TestEvidenceRetryMatchesOrderedImages(t *testing.T) {
	stored := []byte(`[{"filename":"a.png","mime":"image/png","sha256":"aaa","objectKey":"old-a"},{"filename":"b.jpg","mime":"image/jpeg","sha256":"bbb","objectKey":"old-b"}]`)
	first := EvidenceImageMetadata{Filename: "a.png", MIME: "image/png", SHA256: "aaa", ObjectKey: "retry-a"}
	second := EvidenceImageMetadata{Filename: "b.jpg", MIME: "image/jpeg", SHA256: "bbb", ObjectKey: "retry-b"}
	if !sameEvidenceImages(stored, []EvidenceImageMetadata{first, second}) {
		t.Fatal("an unchanged retry may use new attempt keys")
	}
	if sameEvidenceImages(stored, []EvidenceImageMetadata{second, first}) ||
		sameEvidenceImages(stored, []EvidenceImageMetadata{first}) ||
		sameEvidenceImages(stored, []EvidenceImageMetadata{first, {Filename: second.Filename, MIME: second.MIME, SHA256: "changed"}}) {
		t.Fatal("a retry must preserve the count, order and content of its attachments")
	}
}
