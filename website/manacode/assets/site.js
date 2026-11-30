document.querySelectorAll('[data-image]').forEach(button => {
  button.addEventListener('click', () => {
    const shot = document.getElementById('product-shot');
    shot.src = `assets/${button.dataset.image}`;
    shot.alt = button.dataset.alt;
    document.querySelectorAll('[data-image]').forEach(item => {
      const selected = item === button;
      item.classList.toggle('selected', selected);
      item.setAttribute('aria-pressed', String(selected));
    });
  });
});
