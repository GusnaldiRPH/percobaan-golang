// Memperbarui ringkasan layanan (jumlah menunggu, estimasi, nomor dipanggil) secara berkala.
(function () {
  var kartu = document.querySelectorAll("[data-layanan-id]");
  if (!kartu.length) return;

  var jeda = 5000;

  function tulis(card, nama, nilai) {
    var el = card.querySelector('[data-live="' + nama + '"]');
    if (el && el.textContent !== String(nilai)) el.textContent = nilai;
  }

  function muat() {
    fetch("/api/antrean", { headers: { Accept: "application/json" } })
      .then(function (res) {
        if (!res.ok) throw new Error("gagal");
        return res.json();
      })
      .then(function (daftar) {
        daftar.forEach(function (item) {
          var card = document.querySelector('[data-layanan-id="' + item.id + '"]');
          if (!card) return;
          tulis(card, "menunggu", item.menunggu);
          tulis(card, "estimasi", item.estimasiBaru);
          tulis(card, "loket", item.loketAktif);
          tulis(card, "dipanggil", item.sedangDipanggil || "\u2014");
        });
      })
      .catch(function () {});
  }

  setInterval(muat, jeda);
})();
