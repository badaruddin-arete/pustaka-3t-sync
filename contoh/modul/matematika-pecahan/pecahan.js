(function () {
  var penyebut = document.getElementById("penyebut");
  var pembilang = document.getElementById("pembilang");
  var kue = document.getElementById("kue");
  var hasil = document.getElementById("hasil");
  var NS = "http://www.w3.org/2000/svg";
  function batas(n, min, maks) { return Math.min(maks, Math.max(min, n || 0)); }
  function gambar() {
    var b = batas(parseInt(penyebut.value, 10), 1, 12);
    var a = batas(parseInt(pembilang.value, 10), 0, b);
    while (kue.firstChild) kue.removeChild(kue.firstChild);
    var lebar = 360 / b;
    for (var i = 0; i < b; i++) {
      var r = document.createElementNS(NS, "rect");
      r.setAttribute("x", i * lebar + 2);
      r.setAttribute("y", 4);
      r.setAttribute("width", lebar - 4);
      r.setAttribute("height", 52);
      r.setAttribute("rx", 6);
      r.setAttribute("fill", i < a ? "#FAB005" : "#D0EBFF");
      kue.appendChild(r);
    }
    hasil.textContent = "Kamu mengambil " + a + "/" + b + " kue.";
  }
  penyebut.addEventListener("input", gambar);
  pembilang.addEventListener("input", gambar);
  gambar();
})();
