const poster = document.querySelector(".print");
const tones = [
  ["#f94823", "#2851eb", "#f8b802", "#fff8df"],
  ["#fe75af", "#492b97", "#ff592d", "#ffecf4"],
  ["#008079", "#445ede", "#36c4a7", "#def8ff"],
];
const buttons = document.querySelectorAll(".swatches button");
buttons.forEach((button, i) =>
  button.addEventListener("click", () => {
    buttons.forEach((b) =>
      b.setAttribute("aria-pressed", String(b === button)),
    );
    ["--a", "--b", "--c", "background-color"].forEach((key, j) =>
      poster.style.setProperty(key, tones[i][j]),
    );
    document.querySelector("aside small").textContent =
      button.getAttribute("aria-label");
  }),
);
