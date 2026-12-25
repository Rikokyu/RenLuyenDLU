const allowedTags = new Set(["A", "B", "BR", "DIV", "EM", "I", "LI", "OL", "P", "STRONG", "U", "UL"]);

export function sanitizeActivityHtml(value = "") {
  let documentValue = new DOMParser().parseFromString(String(value), "text/html");
  const parsedText = documentValue.body.textContent || "";
  if (
    documentValue.body.childElementCount === 0 &&
    /<\/?(?:a|b|br|div|em|i|li|ol|p|strong|u|ul)\b/i.test(parsedText)
  ) {
    documentValue = new DOMParser().parseFromString(parsedText, "text/html");
  }
  sanitizeChildren(documentValue.body);
  return documentValue.body.innerHTML;
}

function sanitizeChildren(parent) {
  for (const node of Array.from(parent.childNodes)) {
    if (node.nodeType !== Node.ELEMENT_NODE) continue;
    if (!allowedTags.has(node.tagName)) {
      sanitizeChildren(node);
      node.replaceWith(...Array.from(node.childNodes));
      continue;
    }
    const href = node.tagName === "A" ? safeLink(node.getAttribute("href")) : "";
    for (const attribute of Array.from(node.attributes)) {
      node.removeAttribute(attribute.name);
    }
    if (href) {
      node.setAttribute("href", href);
      node.setAttribute("rel", "noopener noreferrer");
      node.setAttribute("target", "_blank");
    }
    sanitizeChildren(node);
  }
}

function safeLink(value) {
  if (!value) return "";
  try {
    const url = new URL(value, window.location.origin);
    return ["http:", "https:", "mailto:"].includes(url.protocol) ? url.href : "";
  } catch {
    return "";
  }
}
