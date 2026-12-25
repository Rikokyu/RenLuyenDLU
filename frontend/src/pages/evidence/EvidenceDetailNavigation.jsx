import { useEffect } from 'react';
import './EvidenceDetailNavigation.css';

export default function EvidenceDetailNavigation({ onPrevious, onNext, disabled, doneButton }) {
  useEffect(() => {
    if (disabled) return;
    const handleKeyDown = (event) => {
      if (event.defaultPrevented || event.isComposing || event.repeat ||
          event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
      const target = event.target;
      if (target instanceof Element &&
          (target.isContentEditable || target.closest('input, textarea, select, [role="textbox"], dialog[open]'))) return;

      const navigate = event.key === 'ArrowLeft' ? onPrevious
        : event.key === 'ArrowRight' ? onNext : null;
      if (!navigate) return;
      event.preventDefault();
      navigate();
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [disabled, onPrevious, onNext]);

  return (
    <div className="evidence-detail-navigation">{doneButton}</div>
  );
}
