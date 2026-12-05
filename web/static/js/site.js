// Interazioni del portfolio. Niente librerie: IntersectionObserver per le
// comparse e requestAnimationFrame per la barra di avanzamento.

/* ---------- comparse allo scroll ---------- */

// I fratelli .reveal nello stesso contenitore entrano in sequenza (--i).
document.querySelectorAll(".cards, .edu, .now-grid").forEach((group) => {
  group.querySelectorAll(":scope > .reveal").forEach((el, i) => el.style.setProperty("--i", i));
});

const revealObserver = new IntersectionObserver(
  (entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      entry.target.classList.add("is-in");
      revealObserver.unobserve(entry.target); // compare una volta sola
    }
  },
  { rootMargin: "0px 0px -10% 0px", threshold: 0.12 }
);
document.querySelectorAll(".reveal, .line").forEach((el) => revealObserver.observe(el));

/* ---------- voce attiva nell'indice ---------- */

const navLinks = new Map(
  [...document.querySelectorAll(".index a")].map((a) => [a.getAttribute("href").slice(1), a])
);

const sectionObserver = new IntersectionObserver(
  (entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      navLinks.forEach((a) => a.classList.remove("is-active"));
      const link = navLinks.get(entry.target.id);
      if (link) {
        link.classList.add("is-active");
        link.scrollIntoView({ block: "nearest", inline: "nearest" }); // utile su mobile
      }
    }
  },
  { rootMargin: "-45% 0px -50% 0px" } // conta la sezione che attraversa il centro dello schermo
);
document.querySelectorAll("main section[id]").forEach((s) => sectionObserver.observe(s));

/* ---------- barra di avanzamento ---------- */

const progress = document.getElementById("progress");
let ticking = false;
function updateProgress() {
  const max = document.documentElement.scrollHeight - window.innerHeight;
  progress.style.transform = `scaleX(${max > 0 ? window.scrollY / max : 0})`;
  ticking = false;
}
window.addEventListener(
  "scroll",
  () => {
    if (!ticking) {
      ticking = true;
      requestAnimationFrame(updateProgress);
    }
  },
  { passive: true }
);
updateProgress();

/* ---------- nome nell'hero sempre su una riga ----------
   Il CSS dà una dimensione massima; se con il font attuale la parola più
   lunga non entra nella larghezza disponibile, la riduciamo in proporzione. */

const heroTitle = document.querySelector(".hero-title");
function fitHero() {
  heroTitle.style.fontSize = "";
  const size = parseFloat(getComputedStyle(heroTitle).fontSize);
  const available = heroTitle.clientWidth;
  const widest = Math.max(...[...heroTitle.querySelectorAll(".line > span")].map((s) => s.scrollWidth));
  if (widest > available) heroTitle.style.fontSize = `${(size * available) / widest * 0.98}px`;
}
fitHero();
// Ricalcola quando cambia la larghezza delle parole (es. arriva un font nuovo)
// o quella dello spazio disponibile (es. si ridimensiona la finestra).
const fitObserver = new ResizeObserver(() => fitHero());
fitObserver.observe(heroTitle);
heroTitle.querySelectorAll(".line > span").forEach((s) => fitObserver.observe(s));

/* ---------- copia dell'email ----------
   Il pulsante copia l'indirizzo negli appunti e lo conferma per 2 secondi.
   Se il browser non permette la copia, apre il client di posta. */

document.querySelectorAll(".copy-email").forEach((btn) => {
  const label = btn.textContent;
  btn.addEventListener("click", async () => {
    const email = btn.dataset.email;
    try {
      await navigator.clipboard.writeText(email);
      btn.textContent = "Email copied ✓";
      btn.classList.add("is-copied");
      setTimeout(() => {
        btn.textContent = label;
        btn.classList.remove("is-copied");
      }, 2000);
    } catch {
      window.location.href = `mailto:${email}`;
    }
  });
});

/* ---------- orologio di Torino ---------- */

const clock = document.getElementById("clock");
const timeFmt = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Europe/Rome",
  hour: "2-digit",
  minute: "2-digit",
});
function tick() {
  clock.textContent = `TRN ${timeFmt.format(new Date())}`;
}
tick();
setInterval(tick, 15_000);
