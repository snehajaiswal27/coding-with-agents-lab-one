interface Review {
  id: number;
  book_id: number;
  rating: number;
  text: string;
  created_at: string;
}

interface Book {
  id: number;
  title: string;
  author: string;
  genre: string;
  cover_url: string;
  created_at: string;
  reviews: Review[];
  average_rating: number;
}

interface BooksPageResponse {
  books: Book[];
  total_count: number;
  page: number;
  total_pages: number;
}

interface StatsResponse {
  total_books: number;
  total_reviews: number;
  average_rating: string;
  genre_breakdown: Record<string, number>;
}

// Page router
const path = window.location.pathname;
if (path === "/" || path === "/index.html") {
  initCatalog();
} else if (path === "/book.html") {
  initBookDetail();
} else if (path === "/stats.html") {
  initStats();
}

// Catalog page
async function initCatalog(): Promise<void> {
  const grid = document.getElementById("book-grid")!;
  const pagination = document.getElementById("pagination-controls")!;
  const form = document.getElementById("add-book-form") as HTMLFormElement;
  const searchBtn = document.getElementById("search-btn")!;
  const searchQ = document.getElementById("search-q") as HTMLInputElement;
  const searchGenre = document.getElementById("search-genre") as HTMLSelectElement;
  const searchMinRating = document.getElementById("search-min-rating") as HTMLSelectElement;

  await loadGenres(searchGenre);

  // Restore form state from URL on load
  const params = new URLSearchParams(window.location.search);
  searchQ.value = params.get("q") || "";
  const genreParam = params.get("genre") || "";
  if (genreParam) searchGenre.value = genreParam;
  const ratingParam = params.get("minRating") || "";
  if (ratingParam) searchMinRating.value = ratingParam;
  const initialPage = parseInt(params.get("page") || "1") || 1;

  await fetchAndRender(initialPage);

  searchBtn.addEventListener("click", () => fetchAndRender(1));
  searchQ.addEventListener("keydown", (e) => {
    if (e.key === "Enter") fetchAndRender(1);
  });

  window.addEventListener("popstate", () => {
    const p = new URLSearchParams(window.location.search);
    searchQ.value = p.get("q") || "";
    searchGenre.value = p.get("genre") || "";
    searchMinRating.value = p.get("minRating") || "";
    fetchAndRender(parseInt(p.get("page") || "1") || 1);
  });

  pagination.addEventListener("click", (e) => {
    const btn = (e.target as HTMLElement).closest("[data-page]");
    if (!btn) return;
    const p = parseInt((btn as HTMLElement).dataset.page!);
    if (!isNaN(p)) fetchAndRender(p);
  });

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const title = (document.getElementById("book-title") as HTMLInputElement).value;
    const author = (document.getElementById("book-author") as HTMLInputElement).value;
    const genre = (document.getElementById("book-genre") as HTMLSelectElement).value;
    const coverUrl = (document.getElementById("book-cover") as HTMLInputElement).value;

    try {
      const res = await fetch("/api/books", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title, author, genre, cover_url: coverUrl }),
      });

      if (!res.ok) {
        const err = await res.json();
        alert(err.error || "Failed to add book");
        return;
      }

      form.reset();
      searchQ.value = "";
      searchGenre.value = "";
      searchMinRating.value = "";
      history.pushState(null, "", "/");
      await loadGenres(searchGenre);
      await fetchAndRender(1);
    } catch {
      alert("Failed to add book. Please try again.");
    }
  });

  async function fetchAndRender(page: number): Promise<void> {
    const p = new URLSearchParams();
    const q = searchQ.value.trim();
    const genre = searchGenre.value;
    const minRating = searchMinRating.value;
    if (q) p.set("q", q);
    if (genre) p.set("genre", genre);
    if (minRating) p.set("minRating", minRating);
    if (page > 1) p.set("page", String(page));

    const qs = p.toString();
    history.pushState(null, "", qs ? "?" + qs : "/");

    try {
      const res = await fetch("/api/books" + (qs ? "?" + qs : ""));
      const data: BooksPageResponse = await res.json();
      renderBookGrid(grid, data.books);
      renderPagination(pagination, data.page, data.total_pages);
    } catch {
      grid.innerHTML = '<p class="error-message">Failed to load books.</p>';
      pagination.innerHTML = "";
    }
  }
}

async function loadGenres(select: HTMLSelectElement): Promise<void> {
  try {
    const res = await fetch("/api/genres");
    const genres: string[] = await res.json();
    const current = select.value;
    select.innerHTML = '<option value="">All genres</option>';
    for (const g of genres) {
      const opt = document.createElement("option");
      opt.value = g;
      opt.textContent = g;
      select.appendChild(opt);
    }
    if (current) select.value = current;
  } catch {
    // Leave the static option in place on error
  }
}

function renderBookGrid(container: HTMLElement, books: Book[]): void {
  if (books.length === 0) {
    container.innerHTML = '<p class="empty-state">No books found.</p>';
    return;
  }

  container.innerHTML = books.map((book) => renderBookCard(book)).join("");

  container.querySelectorAll(".book-card").forEach((card) => {
    card.addEventListener("click", () => {
      const id = (card as HTMLElement).dataset.id;
      window.location.href = `/book.html?id=${id}`;
    });
  });
}

function renderPagination(container: HTMLElement, page: number, totalPages: number): void {
  if (totalPages <= 1) {
    container.innerHTML = "";
    return;
  }

  container.innerHTML = `
    <button class="pagination-btn" data-page="${page - 1}" ${page === 1 ? "disabled" : ""}>← Prev</button>
    <span class="page-indicator">Page ${page} of ${totalPages}</span>
    <button class="pagination-btn" data-page="${page + 1}" ${page === totalPages ? "disabled" : ""}>Next →</button>
  `;
}

function renderBookCard(book: Book): string {
  const coverSrc = book.cover_url || "/placeholder.svg";
  const date = new Date(book.created_at).toLocaleDateString();

  return `
    <div class="book-card" data-id="${book.id}">
      <img src="${coverSrc}" alt="${escapeHtml(book.title)}" onerror="this.src='/placeholder.svg'">
      <div class="book-card-body">
        <h3>${escapeHtml(book.title)}</h3>
        <div class="author">${escapeHtml(book.author)}</div>
        ${book.genre ? `<span class="genre-tag">${escapeHtml(book.genre)}</span>` : ""}
        <div class="date">Added ${date}</div>
      </div>
    </div>
  `;
}

// Book detail page
async function initBookDetail(): Promise<void> {
  const params = new URLSearchParams(window.location.search);
  const id = params.get("id");
  if (!id) {
    document.getElementById("book-detail")!.innerHTML = "<p>No book ID provided.</p>";
    return;
  }

  const detailEl = document.getElementById("book-detail")!;
  const reviewsList = document.getElementById("reviews-list")!;
  const form = document.getElementById("review-form") as HTMLFormElement;
  let bookId = parseInt(id);

  try {
    const res = await fetch(`/api/books/${id}`);
    if (!res.ok) throw new Error("Not found");
    const book: Book = await res.json();

    document.title = `ShelfLife - ${book.title}`;

    const coverSrc = book.cover_url || "/placeholder.svg";
    const date = new Date(book.created_at).toLocaleDateString();

    detailEl.innerHTML = `
      <img src="${coverSrc}" alt="${escapeHtml(book.title)}" onerror="this.src='/placeholder.svg'">
      <div class="book-info">
        <h1>${escapeHtml(book.title)}</h1>
        <div class="author">${escapeHtml(book.author)}</div>
        ${book.genre ? `<span class="genre-tag">${escapeHtml(book.genre)}</span>` : ""}
        <div class="date">Added ${date}</div>
      </div>
    `;

    renderReviews(reviewsList, book.reviews);
  } catch {
    detailEl.innerHTML = '<p class="error-message">Book not found.</p>';
  }

  // Star rating interaction
  const stars = document.querySelectorAll(".star-rating .star");
  const ratingInput = document.getElementById("review-rating") as HTMLInputElement;

  stars.forEach((star) => {
    star.addEventListener("click", () => {
      const val = parseInt((star as HTMLElement).dataset.value!);
      ratingInput.value = val.toString();
      stars.forEach((s) => {
        const sv = parseInt((s as HTMLElement).dataset.value!);
        s.classList.toggle("active", sv <= val);
      });
    });

    star.addEventListener("mouseenter", () => {
      const val = parseInt((star as HTMLElement).dataset.value!);
      stars.forEach((s) => {
        const sv = parseInt((s as HTMLElement).dataset.value!);
        s.classList.toggle("active", sv <= val);
      });
    });
  });

  const starContainer = document.querySelector(".star-rating");
  starContainer?.addEventListener("mouseleave", () => {
    const current = parseInt(ratingInput.value);
    stars.forEach((s) => {
      const sv = parseInt((s as HTMLElement).dataset.value!);
      s.classList.toggle("active", sv <= current);
    });
  });

  // Review form submission
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const rating = parseInt(ratingInput.value);
    const text = (document.getElementById("review-text") as HTMLTextAreaElement).value;

    if (rating < 1 || rating > 5) {
      alert("Please select a star rating.");
      return;
    }

    try {
      const res = await fetch(`/api/books/${bookId}/reviews`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ rating, text }),
      });

      if (!res.ok) {
        const err = await res.json();
        alert(err.error || "Failed to add review");
        return;
      }

      // Reload book to get updated reviews
      const bookRes = await fetch(`/api/books/${bookId}`);
      const book: Book = await bookRes.json();
      renderReviews(reviewsList, book.reviews);

      form.reset();
      ratingInput.value = "0";
      stars.forEach((s) => s.classList.remove("active"));
    } catch {
      alert("Failed to submit review. Please try again.");
    }
  });
}

function renderReviews(container: HTMLElement, reviews: Review[]): void {
  if (reviews.length === 0) {
    container.innerHTML = "<p>No reviews yet. Be the first!</p>";
    return;
  }

  container.innerHTML = reviews
    .map((r) => {
      const date = new Date(r.created_at).toLocaleDateString();
      return `
        <div class="review-card">
          <div class="stars">${renderStars(r.rating)}</div>
          <div class="review-text">${escapeHtml(r.text)}</div>
          <div class="review-date">${date}</div>
        </div>
      `;
    })
    .join("");
}

function renderStars(rating: number): string {
  let s = "";
  for (let i = 1; i <= 5; i++) {
    s += i <= rating ? "★" : "☆";
  }
  return s;
}

// Stats page
async function initStats(): Promise<void> {
  try {
    const res = await fetch("/api/stats");
    const stats: StatsResponse = await res.json();

    document.getElementById("total-books")!.textContent = stats.total_books.toString();
    document.getElementById("avg-rating")!.textContent = stats.average_rating;
    document.getElementById("total-reviews")!.textContent = stats.total_reviews.toString();

    const chart = document.getElementById("genre-chart")!;
    const entries = Object.entries(stats.genre_breakdown).sort((a, b) => b[1] - a[1]);
    const max = entries.length > 0 ? entries[0][1] : 1;

    chart.innerHTML = entries
      .map(([genre, count]) => {
        const pct = (count / max) * 100;
        return `
          <div class="genre-bar-row">
            <div class="genre-bar-label">${escapeHtml(genre)}</div>
            <div class="genre-bar-track">
              <div class="genre-bar-fill" style="width: ${pct}%">${count}</div>
            </div>
          </div>
        `;
      })
      .join("");
  } catch {
    document.getElementById("genre-chart")!.innerHTML =
      '<p class="error-message">Failed to load stats.</p>';
  }
}

// Utility
function escapeHtml(text: string): string {
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}
