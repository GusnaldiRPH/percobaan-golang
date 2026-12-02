// Animasi hujan ringan di latar. Mati bila prefers-reduced-motion aktif.
(function () {
  var kurangiGerak = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var kanvas = document.getElementById("hujan");
  if (!kanvas || kurangiGerak) return;

  var ctx = kanvas.getContext("2d");
  if (!ctx) return;

  var lebar = 0;
  var tinggi = 0;
  var daftarTetes = [];
  var raf = 0;

  function buatTetes(acak) {
    return {
      x: Math.random() * lebar,
      y: acak ? Math.random() * tinggi : -40,
      panjang: 10 + Math.random() * 26,
      kecepatan: 2.5 + Math.random() * 5.5,
      alpha: 0.08 + Math.random() * 0.3,
    };
  }

  function ukuran() {
    lebar = kanvas.width = window.innerWidth;
    tinggi = kanvas.height = window.innerHeight;
    var jumlah = Math.min(150, Math.floor(lebar * 0.075) + 34);
    daftarTetes = [];
    for (var i = 0; i < jumlah; i++) daftarTetes.push(buatTetes(true));
  }

  function gambar() {
    ctx.clearRect(0, 0, lebar, tinggi);
    ctx.lineWidth = 1.2;
    ctx.lineCap = "round";

    for (var i = 0; i < daftarTetes.length; i++) {
      var d = daftarTetes[i];
      ctx.strokeStyle = "rgba(167, 243, 208, " + d.alpha + ")";
      ctx.beginPath();
      ctx.moveTo(d.x, d.y);
      ctx.lineTo(d.x - d.panjang * 0.16, d.y + d.panjang);
      ctx.stroke();

      d.y += d.kecepatan;
      d.x -= d.kecepatan * 0.16;
      if (d.y > tinggi || d.x < -40) daftarTetes[i] = buatTetes(false);
    }

    raf = window.requestAnimationFrame(gambar);
  }

  window.addEventListener("resize", ukuran);
  ukuran();
  gambar();
})();
