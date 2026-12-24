// Auto layout sample. The code follows what Design Tool's exporters write for
// this frame (internal/codegen), with the nested layers left out.
const form = document.querySelector('#layout-controls');
const ticket = document.querySelector('#ticket');
const sizeLabel = document.querySelector('#ticket-size');

const templates = {
  html: s => `<div class="ticket">
  …
</div>

.ticket {
  position: relative;
  display: flex;
  flex-direction: ${s.direction};
  box-sizing: border-box;
  gap: ${s.gap}px;
  padding: ${s.padding}px;
  align-items: center;
  background-color: ${s.fill};
  border-radius: ${s.radius}px;
}`,
  react: s => `export function Ticket() {
  return (
    <div style={{
      position: "relative",
      display: "flex",
      flexDirection: "${s.direction}",
      boxSizing: "border-box",
      gap: "${s.gap}px",
      padding: "${s.padding}px",
      alignItems: "center",
      backgroundColor: "${s.fill}",
      borderRadius: "${s.radius}px"
    }}>
      …
    </div>
  );
}`,
  giode: s => {
    const p = s.padding;
    return `func Ticket() giode.Element {
	return giode.${s.container}(giode.Styles{
		Gap:          ${s.gap},
		Padding:      giode.Inset{Top: ${p}, Right: ${p}, Bottom: ${p}, Left: ${p}},
		Justify:      giode.JustifyStart,
		Align:        giode.AlignCenter,
		Wrap:         giode.WrapNoWrap,
		Background:   "${s.fill}",
		BorderRadius: ${s.radius},
	},
		…
	)
}`;
  }
};

// Values are wrapped in private-use characters, then turned into <mark>
// elements, so the code never passes through innerHTML.
const OPEN = '\uE000', CLOSE = '\uE001';

function render() {
  const data = new FormData(form);
  const values = Object.fromEntries(data);
  values.container = values.direction === 'row' ? 'Row' : 'Stack';

  Object.assign(ticket.style, {
    flexDirection: values.direction,
    gap: values.gap + 'px',
    padding: values.padding + 'px',
    borderRadius: values.radius + 'px',
    backgroundColor: values.fill
  });
  for (const name of ['gap', 'padding', 'radius']) form.elements[name + '-value'].value = values[name];

  const marked = Object.fromEntries(Object.entries(values).map(([key, value]) => [key, OPEN + value + CLOSE]));
  for (const [format, template] of Object.entries(templates)) {
    const parts = template(marked).split(/\uE000(.*?)\uE001/);
    document.querySelector('#code-' + format).replaceChildren(...parts.map((text, i) => {
      if (i % 2 === 0) return text;
      const mark = document.createElement('mark');
      mark.textContent = text;
      return mark;
    }));
  }
}

form.addEventListener('input', render);
form.addEventListener('submit', event => event.preventDefault());
new ResizeObserver(() => {
  sizeLabel.textContent = ticket.offsetWidth + ' × ' + ticket.offsetHeight;
}).observe(ticket);
render();

// Tabs: selection follows focus.
const tabs = [...document.querySelectorAll('[role="tab"]')];

function select(tab) {
  for (const item of tabs) {
    const selected = item === tab;
    item.setAttribute('aria-selected', selected);
    item.tabIndex = selected ? 0 : -1;
    document.getElementById(item.getAttribute('aria-controls')).hidden = !selected;
  }
}

for (const [i, tab] of tabs.entries()) {
  tab.addEventListener('click', () => select(tab));
  tab.addEventListener('keydown', event => {
    const target = {
      ArrowRight: tabs[(i + 1) % tabs.length],
      ArrowLeft: tabs[(i - 1 + tabs.length) % tabs.length],
      Home: tabs[0],
      End: tabs.at(-1)
    }[event.key];
    if (!target) return;
    event.preventDefault();
    select(target);
    target.focus();
  });
}

// Copy button
const copyButton = document.querySelector('#copy-command');
const copyStatus = document.querySelector('#copy-status');
let copyTimer;

copyButton.addEventListener('click', async () => {
  clearTimeout(copyTimer);
  copyStatus.textContent = '';
  let message = 'Copied';
  try {
    await navigator.clipboard.writeText(document.querySelector('#mcp-command').textContent.trim());
  } catch {
    message = 'Copy failed';
  }
  requestAnimationFrame(() => { copyStatus.textContent = message; });
  copyTimer = setTimeout(() => { copyStatus.textContent = ''; }, 2000);
});
