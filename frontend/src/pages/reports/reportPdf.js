const ink = "#172738";
const green = "#12654b";
const muted = "#415368";
const margin = 34;
const scale = 2;

function imagePdf(pages, width, height) {
  const parts = [];
  const offsets = [0];
  let length = 0;
  function write(value) {
    const bytes = typeof value === "string" ? new TextEncoder().encode(value) : value;
    parts.push(bytes);
    length += bytes.length;
  }
  function object(id, value, stream) {
    offsets[id] = length;
    write(`${id} 0 obj\n${value}`);
    if (stream) {
      write("\nstream\n");
      write(stream);
      write("\nendstream");
    }
    write("\nendobj\n");
  }

  write("%PDF-1.4\n");
  object(1, "<< /Type /Catalog /Pages 2 0 R >>");
  object(2, `<< /Type /Pages /Count ${pages.length} /Kids [${pages.map((_, index) => `${index * 3 + 3} 0 R`).join(" ")}] >>`);
  pages.forEach((image, index) => {
    const page = index * 3 + 3;
    const commands = `q ${width} 0 0 ${height} 0 0 cm /Report Do Q`;
    object(page, `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${width} ${height}] /Resources << /XObject << /Report ${page + 1} 0 R >> >> /Contents ${page + 2} 0 R >>`);
    object(page + 1, `<< /Type /XObject /Subtype /Image /Width ${width * scale} /Height ${height * scale} /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length ${image.length} >>`, image);
    object(page + 2, `<< /Length ${commands.length} >>`, commands);
  });
  const xref = length;
  write(`xref\n0 ${offsets.length}\n0000000000 65535 f \n`);
  for (const offset of offsets.slice(1)) write(`${String(offset).padStart(10, "0")} 00000 n \n`);
  write(`trailer\n<< /Size ${offsets.length} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`);
  return new Blob(parts, { type: "application/pdf" });
}

export function downloadA4Report({ title, filename, metadata, cards = [], sections, landscape = false }) {
  const [width, height] = landscape ? [842, 595] : [595, 842];
  const contentWidth = width - margin * 2;
  const bottom = height - margin - 12;
  const canvas = document.createElement("canvas");
  canvas.width = width * scale;
  canvas.height = height * scale;
  const context = canvas.getContext("2d");
  context.scale(scale, scale);
  context.textBaseline = "top";
  const pages = [];
  let y;

  function font(size, bold) {
    context.font = `${bold ? "bold " : ""}${size}px Arial, sans-serif`;
  }
  function fill(color, x, top, w, h) {
    context.fillStyle = color;
    context.fillRect(x, top, w, h);
  }
  function text(value, x, top, { size = 10, bold = false, color = ink } = {}) {
    font(size, bold);
    context.fillStyle = color;
    context.fillText(value, x, top);
  }
  function wrap(value, w, size, bold) {
    font(size, bold);
    return String(value ?? "—").split("\n").flatMap((paragraph) => {
      const lines = [];
      let line = "";
      for (const word of paragraph.split(/\s+/)) {
        if (line && context.measureText(`${line} ${word}`).width > w) {
          lines.push(line);
          line = "";
        }
        if (context.measureText(word).width <= w) {
          line = line ? `${line} ${word}` : word;
          continue;
        }
        for (const character of word) {
          if (context.measureText(line + character).width > w) {
            lines.push(line);
            line = "";
          }
          line += character;
        }
      }
      lines.push(line);
      return lines;
    });
  }
  function paragraph(value, options = {}) {
    const { size = 10 } = options;
    for (const line of wrap(value, contentWidth, size, options.bold)) {
      text(line, margin, y, options);
      y += size + 4;
    }
  }
  function finishPage() {
    text(`Trang ${pages.length + 1}`, width - margin - 45, height - margin, { color: muted });
    pages.push(Uint8Array.from(atob(canvas.toDataURL("image/jpeg", 0.94).split(",")[1]), (char) => char.charCodeAt(0)));
  }
  function beginPage() {
    fill("#fff", 0, 0, width, height);
    y = margin;
    paragraph("RÈN LUYỆN DLU", { color: green, bold: true });
    paragraph(title, { size: pages.length ? 15 : 21, bold: true });
    if (!pages.length) {
      for (const detail of metadata) paragraph(detail, { color: muted });
    }
    fill(green, margin, y + 3, contentWidth, 2);
    y += 14;
  }

  beginPage();
  for (let index = 0; index < cards.length; index += 2) {
    const w = (contentWidth - 8) / 2;
    const group = cards.slice(index, index + 2).map((card) => ({ ...card, lines: card.detail ? wrap(card.detail, w - 22, 9) : [] }));
    const h = 65 + Math.max(...group.map((card) => card.lines.length)) * 12;
    group.forEach((card, column) => {
      const x = margin + column * (w + 8);
      fill("#edf6f1", x, y, w, h);
      fill(green, x, y, 3, h);
      text(card.label, x + 11, y + 9, { bold: true });
      text(card.value, x + 11, y + 24, { bold: true, size: 19, color: green });
      card.lines.forEach((line, i) => text(line, x + 11, y + 48 + i * 12, { size: 9, color: muted }));
      if (card.previous != null) text(`Kỳ trước: ${card.previous}`, x + 11, y + h - 15, { size: 9 });
    });
    y += h + 8;
  }

  for (const section of sections) {
    const widths = section.widths.map((weight) => weight * contentWidth);
    const header = section.columns.map((label, index) => wrap(label, widths[index] - 12, 9, true));
    const headerHeight = Math.max(...header.map((lines) => lines.length)) * 12 + 12;
    function row(lines, h, background, headerRow = false) {
      fill(background, margin, y, contentWidth, h);
      let x = margin;
      lines.forEach((cell, index) => {
        const highlighted = section.highlights?.includes(index);
        const color = headerRow || highlighted ? green : ink;
        cell.forEach((line, i) => text(line, x + 6, y + 6 + i * 12, { size: 9, bold: headerRow || highlighted, color }));
        x += widths[index];
      });
      fill("#ced8de", margin, y + h - 0.5, contentWidth, 0.5);
      y += h;
    }
    if (y + headerHeight + 76 > bottom) {
      finishPage(); beginPage();
    }
    if (section.title) paragraph(section.title, { size: 14, bold: true });
    if (section.note) paragraph(section.note, { color: muted });
    row(header, headerHeight, "#e1eee8", true);
    if (!section.rows.length) {
      y += 6;
      paragraph("Không có dữ liệu trong kỳ báo cáo.", { color: muted });
    }
    section.rows.forEach((cells, index) => {
      const lines = cells.map((cell, column) => wrap(cell, widths[column] - 12, 9, section.highlights?.includes(column)));
      let consumed = 0;
      const lineCount = Math.max(...lines.map((cell) => cell.length));
      while (consumed < lineCount) {
        let capacity = Math.floor((bottom - y - 12) / 12);
        if (capacity < Math.min(lineCount - consumed, 4)) {
          finishPage(); beginPage();
          row(header, headerHeight, "#e1eee8", true);
          capacity = Math.floor((bottom - y - 12) / 12);
        }
        const count = Math.min(capacity, lineCount - consumed);
        row(lines.map((cell) => cell.slice(consumed, consumed + count)), count * 12 + 12, index % 2 ? "#f2f6f8" : "#fff");
        consumed += count;
      }
    });
    y += 14;
  }

  finishPage();
  const url = URL.createObjectURL(imagePdf(pages, width, height));
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.append(link);
  try {
    link.click();
  } finally {
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
  }
}
