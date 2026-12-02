// Memantau status tiket: perbarui posisi/estimasi, muat ulang bila status berubah.
(function () {
  var root = document.getElementById("halaman-tiket");
  if (!root) return;

  var id = root.getAttribute("data-id");
  var status = root.getAttribute("data-status");
  var jeda = 5000;

  function tulis(nama, nilai) {
    var el = root.querySelector('[data-live="' + nama + '"]');
    if (el && el.textContent !== String(nilai)) el.textContent = nilai;
  }

  function muat() {
    fetch("/api/tiket/" + encodeURIComponent(id), { headers: { Accept: "application/json" } })
      .then(function (res) {
        if (!res.ok) throw new Error("gagal");
        return res.json();
      })
      .then(function (data) {
        if (data.status !== status) {
          window.location.reload();
          return;
        }
        tulis("posisi", data.posisi);
        tulis("estimasi", data.estimasi);
      })
      .catch(function () {});
  }

  setInterval(muat, jeda);
})();
