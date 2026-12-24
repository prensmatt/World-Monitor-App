
const API_BASE_URL = "http://localhost:8085/api/v1";

const currencyCountryMap = {
    USD: "us",
    EUR: "eu",
    GBP: "gb",
    JPY: "jp",
    AZN: "az",
    TRY: "tr",
    RUB: "ru",
    CHF: "ch",
    CAD: "ca",
    AUD: "au",
    NZD: "nz",
    CNY: "cn",
    INR: "in",
    KRW: "kr",
    BRL: "br",
    MXN: "mx",
    SGD: "sg",
    HKD: "hk",
    SEK: "se",
    NOK: "no",
    DKK: "dk",
    PLN: "pl",
    CZK: "cz",
    HUF: "hu",
    UAH: "ua",
    AED: "ae",
    SAR: "sa",
    AFN: "af",
    AMD: "am",
    GEL: "ge",
    KZT: "kz",
    PKR: "pk",
    THB: "th",
    IDR: "id",
    MYR: "my",
    PHP: "ph",
    VND: "vn",
    ZAR: "za",
    EGP: "eg",
    ILS: "il"
};

const currencyFlagEmojiMap = {
    EUR: "🇪🇺"
};

const elements = {
    // Dashboard
    totalRecords: document.getElementById("total-records"),
    baseCurrency: document.getElementById("base-currency"),
    quoteCurrencies: document.getElementById("quote-currencies"),
    latestDate: document.getElementById("latest-date"),

    // Current exchange rates
    ratesTableBody: document.getElementById("rates-table-body"),
    baseFilter: document.getElementById("base-currency-filter"),
    searchInput: document.getElementById("search-input"),
    sortFilter: document.getElementById("sort-select"),
    refreshButton: document.getElementById("refresh-btn"),
    errorMessage: document.getElementById("error-message"),
    loading: document.getElementById("loading"),
    apiStatus: document.getElementById("api-status"),

    // Archived exchange rates
    archiveBase: document.getElementById("archive-base"),
    archiveQuote: document.getElementById("archive-quote"),
    archiveFrom: document.getElementById("archive-from"),
    archiveTo: document.getElementById("archive-to"),
    archiveSearchButton: document.getElementById("archive-search-btn"),
    archiveTableBody: document.getElementById("archive-table-body"),
    archiveError: document.getElementById("archive-error"),
    archiveLoading: document.getElementById("archive-loading"),
    archivePrevButton: document.getElementById("archive-prev-btn"),
    archiveNextButton: document.getElementById("archive-next-btn"),
    archivePageInfo: document.getElementById("archive-page-info"),

    // Currency converter
    converterAmount: document.getElementById("converter-amount"),
    converterBase: document.getElementById("converter-base"),
    converterQuote: document.getElementById("converter-quote"),
    converterSwapButton: document.getElementById("swap-currencies-btn"),
    converterResult: document.getElementById("converter-result"),
    converterRate: document.getElementById("converter-rate"),
    converterError: document.getElementById("converter-error")
};

let allRates = [];

let archivePage = 1;
const archiveLimit = 50;
let archiveTotalPages = 0;

// Stores fetched rates by base currency.
// This prevents unnecessary API requests when converting repeatedly.
const converterRateCache = new Map();

// Prevents older requests from overwriting newer converter results.
let converterRequestId = 0;

// --------------------------------------------------
// Currency flags
// --------------------------------------------------

function getCurrencyFlag(currency) {
    const countryCode = currencyCountryMap[currency];

    if (!countryCode) {
        return "";
    }

    return `https://flagcdn.com/w40/${countryCode}.png`;
}

function getCurrencyFlagEmoji(currency) {
    if (currencyFlagEmojiMap[currency]) {
        return currencyFlagEmojiMap[currency];
    }

    const countryCode = currencyCountryMap[currency];

    if (!countryCode) {
        return "";
    }

    return String.fromCodePoint(
        ...[...countryCode.toUpperCase()].map(
            char => 127397 + char.charCodeAt(0)
        )
    );
}

function renderCurrency(currency) {
    const flag = getCurrencyFlag(currency);
    const emoji = getCurrencyFlagEmoji(currency);

    if (flag) {
        return `
            <span class="currency-badge">
                <img
                    src="${flag}"
                    alt="${escapeHTML(currency)} flag"
                    class="currency-flag"
                    onerror="this.style.display='none'"
                >
                <span>${escapeHTML(currency)}</span>
            </span>
        `;
    }

    return `
        <span class="currency-badge">
            ${emoji ? `${emoji} ` : ""}
            ${escapeHTML(currency)}
        </span>
    `;
}

// --------------------------------------------------
// API status
// --------------------------------------------------

function setAPIStatus(online) {
    if (!elements.apiStatus) return;

    elements.apiStatus.textContent = online
        ? "API Connected"
        : "API Offline";

    const indicator = document.querySelector(".status-indicator");

    if (indicator) {
        indicator.style.backgroundColor = online
            ? "#22c55e"
            : "#ef4444";
    }
}

// --------------------------------------------------
// Current exchange rates
// --------------------------------------------------

async function loadExchangeRates() {
    const baseCurrency = elements.baseFilter.value;

    showLoading(true);
    hideError();

    try {
        const response = await fetch(
            `${API_BASE_URL}/exchange-rates?base=${encodeURIComponent(baseCurrency)}`
        );

        if (!response.ok) {
            throw new Error(
                `API request failed with status ${response.status}`
            );
        }

        const data = await response.json();

        if (!Array.isArray(data)) {
            throw new Error("Unexpected API response format.");
        }

        allRates = data;

        // Update the converter cache using the rates already loaded.
        converterRateCache.set(baseCurrency, data);

        updateDashboard();
        renderTable();

        setAPIStatus(true);

    } catch (error) {
        console.error("Failed to load exchange rates:", error);

        allRates = [];

        updateDashboard();
        renderEmptyTable("Unable to load exchange rates.");

        showError(error.message);
        setAPIStatus(false);

    } finally {
        showLoading(false);
    }
}

// --------------------------------------------------
// Dashboard statistics
// --------------------------------------------------

function updateDashboard() {
    const baseCurrency = elements.baseFilter.value;

    const quoteCurrencies = new Set(
        allRates.map(rate => rate.quote_currency)
    );

    const latestDate = allRates.length > 0
        ? allRates.reduce((latest, rate) => {
            return rate.date > latest ? rate.date : latest;
        }, allRates[0].date)
        : null;

    elements.totalRecords.textContent = allRates.length;
    elements.baseCurrency.textContent = baseCurrency;
    elements.quoteCurrencies.textContent = quoteCurrencies.size;

    elements.latestDate.textContent = latestDate
        ? formatDate(latestDate)
        : "-";
}

// --------------------------------------------------
// Current rates table
// --------------------------------------------------

function renderTable() {
    const searchTerm = elements.searchInput.value
        .trim()
        .toUpperCase();

    const sortOption = elements.sortFilter.value;

    let filteredRates = allRates.filter(rate =>
        rate.quote_currency.includes(searchTerm)
    );

    filteredRates.sort((a, b) => {
        switch (sortOption) {
            case "quote-asc":
                return a.quote_currency.localeCompare(b.quote_currency);

            case "quote-desc":
                return b.quote_currency.localeCompare(a.quote_currency);

            case "rate-asc":
                return Number(a.rate) - Number(b.rate);

            case "rate-desc":
                return Number(b.rate) - Number(a.rate);

            case "date-asc":
                return new Date(a.date) - new Date(b.date);

            case "date-desc":
                return new Date(b.date) - new Date(a.date);

            default:
                return 0;
        }
    });

    if (filteredRates.length === 0) {
        renderEmptyTable("No exchange rates found.");
        return;
    }

    elements.ratesTableBody.innerHTML = filteredRates.map(rate => `
        <tr>
            <td>${renderCurrency(rate.quote_currency)}</td>
            <td>${renderCurrency(rate.base_currency)}</td>
            <td>${formatRate(rate.rate)}</td>
            <td>${formatDate(rate.date)}</td>
        </tr>
    `).join("");
}

function renderEmptyTable(message) {
    elements.ratesTableBody.innerHTML = `
        <tr>
            <td colspan="4">${escapeHTML(message)}</td>
        </tr>
    `;
}

// --------------------------------------------------
// Currency converter
// --------------------------------------------------

async function getRatesForCurrency(baseCurrency) {
    // Return cached rates if we already fetched this base currency.
    if (converterRateCache.has(baseCurrency)) {
        return converterRateCache.get(baseCurrency);
    }

    const response = await fetch(
        `${API_BASE_URL}/exchange-rates?base=${encodeURIComponent(baseCurrency)}`
    );

    if (!response.ok) {
        throw new Error(
            `Could not load ${baseCurrency} exchange rates.`
        );
    }

    const data = await response.json();

    if (!Array.isArray(data)) {
        throw new Error("Unexpected exchange rate response.");
    }

    converterRateCache.set(baseCurrency, data);

    return data;
}

async function getConversionRate(baseCurrency, quoteCurrency) {
    if (baseCurrency === quoteCurrency) {
        return 1;
    }

    // First, try to find the requested pair directly.
    const directRates = await getRatesForCurrency(baseCurrency);

    const directRate = directRates.find(rate =>
        rate.base_currency === baseCurrency &&
        rate.quote_currency === quoteCurrency
    );

    if (directRate) {
        const value = Number(directRate.rate);

        if (Number.isFinite(value) && value > 0) {
            return value;
        }
    }

    // If the direct pair is unavailable, try the reverse pair.
    const reverseRates = await getRatesForCurrency(quoteCurrency);

    const reverseRate = reverseRates.find(rate =>
        rate.base_currency === quoteCurrency &&
        rate.quote_currency === baseCurrency
    );

    if (reverseRate) {
        const value = Number(reverseRate.rate);

        if (Number.isFinite(value) && value > 0) {
            return 1 / value;
        }
    }

    throw new Error(
        `Exchange rate ${baseCurrency}/${quoteCurrency} is not available.`
    );
}

async function convertCurrency() {
    const requestId = ++converterRequestId;

    const amount = Number(elements.converterAmount.value);
    const baseCurrency = elements.converterBase.value;
    const quoteCurrency = elements.converterQuote.value;

    hideConverterError();

    if (elements.converterAmount.value.trim() === "" ||
        !Number.isFinite(amount) ||
        amount < 0) {
        elements.converterResult.textContent = "-";
        elements.converterRate.textContent = "Enter a valid amount.";
        return;
    }

    elements.converterResult.textContent = "Calculating...";
    elements.converterRate.textContent = "Loading exchange rate...";

    try {
        const exchangeRate = await getConversionRate(
            baseCurrency,
            quoteCurrency
        );

        // Ignore outdated responses.
        if (requestId !== converterRequestId) {
            return;
        }

        const convertedAmount = amount * exchangeRate;

        elements.converterResult.textContent =
            `${formatAmount(convertedAmount)} ${quoteCurrency}`;

        elements.converterRate.textContent =
            `1 ${baseCurrency} = ${formatRate(exchangeRate)} ${quoteCurrency}`;

    } catch (error) {
        if (requestId !== converterRequestId) {
            return;
        }

        console.error("Currency conversion failed:", error);

        elements.converterResult.textContent = "-";
        elements.converterRate.textContent = "Conversion unavailable.";

        showConverterError(error.message);
    }
}

function swapCurrencies() {
    const currentBase = elements.converterBase.value;
    const currentQuote = elements.converterQuote.value;

    elements.converterBase.value = currentQuote;
    elements.converterQuote.value = currentBase;

    convertCurrency();
}

function formatAmount(amount) {
    if (!Number.isFinite(amount)) {
        return "-";
    }

    return amount.toLocaleString("en-US", {
        minimumFractionDigits: 2,
        maximumFractionDigits: 8
    });
}

function showConverterError(message) {
    elements.converterError.textContent = message;
    elements.converterError.classList.remove("hidden");
}

function hideConverterError() {
    elements.converterError.textContent = "";
    elements.converterError.classList.add("hidden");
}

// --------------------------------------------------
// Archived exchange rates
// --------------------------------------------------

async function loadArchivedRates() {
    const base = elements.archiveBase.value;
    const quote = elements.archiveQuote.value.trim().toUpperCase();
    const from = elements.archiveFrom.value;
    const to = elements.archiveTo.value;

    hideArchiveError();

    if (quote && !/^[A-Z]{3}$/.test(quote)) {
        showArchiveError("Quote currency must contain exactly 3 letters.");
        return;
    }

    if (from && to && from > to) {
        showArchiveError("From date cannot be later than To date.");
        return;
    }

    const params = new URLSearchParams({
        base: base,
        page: archivePage,
        limit: archiveLimit
    });

    if (quote) {
        params.set("quote", quote);
    }

    if (from) {
        params.set("from", from);
    }

    if (to) {
        params.set("to", to);
    }

    showArchiveLoading(true);

    try {
        const response = await fetch(
            `${API_BASE_URL}/exchange-rates/archive?${params.toString()}`
        );

        if (!response.ok) {
            const message = await response.text();

            throw new Error(
                message || `API request failed: ${response.status}`
            );
        }

        const result = await response.json();

        if (!result || !Array.isArray(result.data)) {
            throw new Error("Unexpected archive API response format.");
        }

        archiveTotalPages = Number(result.total_pages) || 0;
        archivePage = Number(result.page) || archivePage;

        renderArchivedRates(result.data);
        updateArchivePagination();

    } catch (error) {
        console.error("Failed to load archived rates:", error);

        elements.archiveTableBody.innerHTML = `
            <tr>
                <td colspan="5">Unable to load archived records.</td>
            </tr>
        `;

        archiveTotalPages = 0;
        updateArchivePagination();

        showArchiveError(error.message);

    } finally {
        showArchiveLoading(false);
    }
}

// --------------------------------------------------
// Archived rates table
// --------------------------------------------------

function renderArchivedRates(rates) {
    if (!rates || rates.length === 0) {
        elements.archiveTableBody.innerHTML = `
            <tr>
                <td colspan="5">No archived exchange rates found.</td>
            </tr>
        `;
        return;
    }

    elements.archiveTableBody.innerHTML = rates.map(rate => `
        <tr>
            <td>${formatDate(rate.date)}</td>
            <td>${renderCurrency(rate.base_currency)}</td>
            <td>${renderCurrency(rate.quote_currency)}</td>
            <td>${formatRate(rate.rate)}</td>
            <td>${formatDateTime(rate.updated_at)}</td>
        </tr>
    `).join("");
}

// --------------------------------------------------
// Archive pagination
// --------------------------------------------------

function updateArchivePagination() {
    elements.archivePageInfo.textContent =
        `Page ${archivePage} of ${archiveTotalPages}`;

    elements.archivePrevButton.disabled = archivePage <= 1;

    elements.archiveNextButton.disabled =
        archiveTotalPages === 0 ||
        archivePage >= archiveTotalPages;
}

function goToPreviousArchivePage() {
    if (archivePage <= 1) return;

    archivePage--;
    loadArchivedRates();
}

function goToNextArchivePage() {
    if (archivePage >= archiveTotalPages) return;

    archivePage++;
    loadArchivedRates();
}

// --------------------------------------------------
// Formatting helpers
// --------------------------------------------------

function formatDate(date) {
    if (!date) return "-";

    // Avoid timezone shifting for date-only strings.
    const dateOnly = String(date).match(/^\d{4}-\d{2}-\d{2}$/);

    if (dateOnly) {
        const [year, month, day] = date.split("-").map(Number);

        return new Date(year, month - 1, day).toLocaleDateString();
    }

    const parsedDate = new Date(date);

    if (Number.isNaN(parsedDate.getTime())) {
        return date;
    }

    return parsedDate.toLocaleDateString();
}

function formatDateTime(date) {
    if (!date) return "-";

    const parsedDate = new Date(date);

    if (Number.isNaN(parsedDate.getTime())) {
        return date;
    }

    return parsedDate.toLocaleString();
}

function formatRate(rate) {
    const number = Number(rate);

    if (!Number.isFinite(number)) {
        return "-";
    }

    return number.toLocaleString("en-US", {
        maximumFractionDigits: 12
    });
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, char => {
        const entities = {
            "&": "&amp;",
            "<": "&lt;",
            ">": "&gt;",
            '"': "&quot;",
            "'": "&#039;"
        };

        return entities[char];
    });
}

// --------------------------------------------------
// Loading and error messages
// --------------------------------------------------

function showLoading(show) {
    elements.loading.classList.toggle("hidden", !show);
}

function showArchiveLoading(show) {
    elements.archiveLoading.classList.toggle("hidden", !show);
}

function showError(message) {
    elements.errorMessage.textContent = message;
    elements.errorMessage.classList.remove("hidden");
}

function hideError() {
    elements.errorMessage.textContent = "";
    elements.errorMessage.classList.add("hidden");
}

function showArchiveError(message) {
    elements.archiveError.textContent = message;
    elements.archiveError.classList.remove("hidden");
}

function hideArchiveError() {
    elements.archiveError.textContent = "";
    elements.archiveError.classList.add("hidden");
}

// --------------------------------------------------
// Event listeners
// --------------------------------------------------

// Current exchange rates
elements.refreshButton.addEventListener("click", loadExchangeRates);

elements.baseFilter.addEventListener("change", loadExchangeRates);

elements.searchInput.addEventListener("input", renderTable);

elements.sortFilter.addEventListener("change", renderTable);

// Currency converter
elements.converterAmount.addEventListener("input", convertCurrency);

elements.converterBase.addEventListener("change", convertCurrency);

elements.converterQuote.addEventListener("change", convertCurrency);

elements.converterSwapButton.addEventListener("click", swapCurrencies);

// Archived exchange rates
elements.archiveSearchButton.addEventListener("click", () => {
    archivePage = 1;
    loadArchivedRates();
});

elements.archivePrevButton.addEventListener(
    "click",
    goToPreviousArchivePage
);

elements.archiveNextButton.addEventListener(
    "click",
    goToNextArchivePage
);

// --------------------------------------------------
// Sidebar navigation
// --------------------------------------------------

const navLinks = document.querySelectorAll(".nav-link");
const pageSections = document.querySelectorAll(".page-section");

navLinks.forEach(link => {
    link.addEventListener("click", event => {
        event.preventDefault();

        const targetId = link.getAttribute("href").substring(1);
        const targetSection = document.getElementById(targetId);

        if (!targetSection) return;

        navLinks.forEach(navLink =>
            navLink.classList.remove("active")
        );

        pageSections.forEach(section =>
            section.classList.remove("active")
        );

        link.classList.add("active");
        targetSection.classList.add("active");
    });
});

// --------------------------------------------------
// Initial application load
// --------------------------------------------------

loadExchangeRates();

// Load the initial converter result.
convertCurrency();
