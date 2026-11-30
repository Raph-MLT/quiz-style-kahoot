// Actualisation automatique (B2) : aucune logique de jeu ici. Le serveur dit seulement
// si la partie a changé ; si oui, on recharge la page. Le compte à rebours n'est qu'un
// affichage : c'est le serveur qui décide de la fin du temps.
const poll = document.body.dataset.poll;
if (poll) {
  setInterval(async () => {
    try {
      const r = await fetch(poll, { cache: "no-store" });
      if (r.ok && (await r.text()).trim() !== document.body.dataset.version) location.reload();
    } catch (e) { /* réseau coupé : on réessaie au prochain tour */ }
  }, 1500);
}
for (const el of document.querySelectorAll("[data-seconds]")) {
  let s = Number(el.dataset.seconds);
  setInterval(() => { if (s > 0) el.textContent = --s; }, 1000);
}
