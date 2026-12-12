import { useEffect, useRef, useState } from 'react';
import { evidenceApi } from '../../services/evidenceService';
import './EvidenceImageGallery.css';

function EvidenceImages({ evidenceId, forReview, names }) {
  const viewer = useRef(null);
  const [images, setImages] = useState({});
  const [selectedIndex, setSelectedIndex] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    const urls = [];
    names.forEach((_, index) => {
      evidenceApi.getEvidenceImage(evidenceId, forReview, index, controller.signal)
        .then((blob) => {
          if (controller.signal.aborted) return;
          const url = URL.createObjectURL(blob);
          urls.push(url);
          setImages((current) => ({ ...current, [index]: { url } }));
        })
        .catch(() => {
          if (!controller.signal.aborted) {
            setImages((current) => ({ ...current, [index]: { failed: true } }));
          }
        });
    });
    return () => {
      controller.abort();
      urls.forEach((url) => URL.revokeObjectURL(url));
    };
  }, [evidenceId, forReview, names]);

  function markFailed(index) {
    setImages((current) => ({ ...current, [index]: { failed: true } }));
  }

  function moveImage(direction) {
    setSelectedIndex((current) => Math.max(0, Math.min(names.length - 1, current + direction)));
  }

  function navigateImages(event) {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
    event.preventDefault();
    event.stopPropagation();
    if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    moveImage(event.key === 'ArrowLeft' ? -1 : 1);
  }

  const selected = images[selectedIndex];

  return (
    <div className="evidence-image-gallery evidence-image-gallery--detail">
      {names.map((name, index) => {
        const image = images[index];
        return (
          <figure key={index}>
            {image?.failed ? <p role="alert">Không thể hiển thị ảnh này.</p> : image?.url ? (
              <button type="button" className="evidence-image-open" aria-label={'Xem ảnh ' + name}
                aria-haspopup="dialog" onClick={() => {
                  setSelectedIndex(index);
                  viewer.current.showModal();
                }}>
                <img src={image.url} alt={name} onError={() => markFailed(index)} />
              </button>
            ) : <p role="status">Đang tải ảnh.</p>}
            <figcaption>{name}</figcaption>
          </figure>
        );
      })}
      <dialog ref={viewer} className="evidence-image-viewer" aria-label="Xem ảnh minh chứng"
        onKeyDown={navigateImages}
        onClick={(event) => {
          if (event.target === event.currentTarget) viewer.current.close();
        }}>
        <div className="evidence-image-viewer-content">
          <header className="evidence-image-viewer-header">
            <strong aria-live="polite">{selectedIndex + 1}/{names.length} · {names[selectedIndex]}</strong>
            <button type="button" autoFocus onClick={() => viewer.current.close()}>Đóng ảnh</button>
          </header>
          <div className="evidence-image-viewer-stage">
            {names.length > 1 && (
              <button type="button" className="evidence-image-arrow" aria-label="Ảnh trước"
                aria-disabled={selectedIndex === 0} onClick={() => moveImage(-1)}>
                <span aria-hidden="true">‹</span>
              </button>
            )}
            <div className="evidence-image-viewer-media">
              {selected?.failed ? <p role="alert" style={{ padding: '12px 14px' }}>Không thể hiển thị ảnh này.</p> : selected?.url ? (
                <img key={selectedIndex} src={selected.url} alt={names[selectedIndex]} onError={() => markFailed(selectedIndex)} />
              ) : <p role="status" style={{ padding: '12px 14px' }}>Đang tải ảnh.</p>}
            </div>
            {names.length > 1 && (
              <button type="button" className="evidence-image-arrow" aria-label="Ảnh sau"
                aria-disabled={selectedIndex === names.length - 1} onClick={() => moveImage(1)}>
                <span aria-hidden="true">›</span>
              </button>
            )}
          </div>
        </div>
      </dialog>
    </div>
  );
}

export default function EvidenceImageGallery({ evidenceId, forReview = false }) {
  const [names, setNames] = useState(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    evidenceApi.getEvidenceImageNames(evidenceId, forReview, controller.signal)
      .then((images) => {
        if (!controller.signal.aborted) setNames(images);
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      });
    return () => controller.abort();
  }, [evidenceId, forReview]);

  if (failed) return <p role="alert">Không thể tải danh sách ảnh minh chứng.</p>;
  if (!names) return <p role="status">Đang tải danh sách ảnh.</p>;
  if (!names.length) return <p>Minh chứng này chưa có ảnh đính kèm.</p>;

  return <EvidenceImages evidenceId={evidenceId} forReview={forReview} names={names} />;
}
