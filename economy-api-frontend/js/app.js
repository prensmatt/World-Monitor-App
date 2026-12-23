
const API_BASE_URL = "http://localhost:8085/api/v1";

const elements = {
    totalRecords: document.getElementById("total-records"),
    baseCurrency: document.getElementById("base-currency"),
    quoteCount: document.getElementById("quote-count"),
    latestDate: document.getElementById("latest-date"),
    tableBody: document.getElementById("rates-table-body"),
    baseFilter: document.getElementById("base-filter"),
    searchInput: document.getElementById("search-input"),
    sortFilter: document.getElementById("sort-filter"),
    refreshButton: document.getElementById("refresh-btn"),
    resultsCount: document.getElementById("results-count"),
    errorMessage: document.getElementById("error-message"),
    loading: document.getElementById("loading"),
    apiStatus: document.getElementById("api-status")
};

let allRates = [];

async function loadExchangeRates() {
    const baseCurrency = elements.baseFilter.value;

    elements.loading.classList.remove("hidden");
    elements.errorMessage.classList.add("hidden");
    elements.refreshButton.disabled = true;

    elements.tableBody.innerHTML = `
        <tr>
            <td colspan="6" class="empty-state">Loading...</td>
        </tr>
    `;

    try {
        const response = await fetch(
            `${API_BASE_URL}/exchange-rates?base=${encodeURIComponent(baseCurrency)}`
        );

        if (!response.ok) {
            throw new Error(`API returned HTTP ${response.status}`);
        }

        const rates = await response.json();

        if (!Array.isArray(rates)) {
            throw new Error("Unexpected API response format.");
        }

        allRates = rates;

        elements.apiStatus.textContent = "Online";

        updateDashboard();
        renderTable();

    } catch (error) {
        allRates = [];

        elements.apiStatus.textContent = "Offline";

        elements.totalRecords.textContent = "--";
        elements.quoteCount.textContent = "--";
        elements.latestDate.textContent = "--";

        showError(
            `Could not load exchange rates. ${error.message}`
        );

        renderEmptyTable("Unable to load exchange rates.");

    } finally {
        elements.loading.classList.add("hidden");
        elements.refreshButton.disabled = false;
    }
}

function updateDashboard() {
    const uniqueCurrencies = new Set(
        allRates.map(rate => rate.quote_currency)
    );

    const latestTimestamp = allRates.reduce((latest, rate) => {
        const timestamp = new Date(rate.date).getTime();

        return Number.isFinite(timestamp)
            ? Math.max(latest, timestamp)
            : latest;
    }, 0);

    elements.totalRecords.textContent = allRates.length;

    elements.baseCurrency.textContent =
        elements.baseFilter.value;

    elements.quoteCount.textContent =
        uniqueCurrencies.size;

    elements.latestDate.textContent = latestTimestamp
        ? new Date(latestTimestamp).toLocaleDateString()
        : "--";
}

function renderTable() {
    const searchValue =
        elements.searchInput.value.trim().toUpperCase();

    let filteredRates = allRates.filter(rate =>
        String(rate.quote_currency || "")
            .toUpperCase()
            .includes(searchValue)
    );

    const sortValue = elements.sortFilter.value;

    filteredRates.sort((a, b) => {
        switch (sortValue) {
            case "rate-desc":
                return Number(b.rate) - Number(a.rate);

            case "rate-asc":
                return Number(a.rate) - Number(b.rate);

            case "date-desc":
                return new Date(b.date) - new Date(a.date);

            case "quote":
            default:
                return String(a.quote_currency)
                    .localeCompare(String(b.quote_currency));
        }
    });

    if (filteredRates.length === 0) {
        renderEmptyTable("No exchange rates found.");
        elements.resultsCount.textContent = "0 records";
        return;
    }

    elements.tableBody.innerHTML = filteredRates.map(rate => `
        <tr>
            <td>${escapeHTML(rate.id)}</td>
            <td>${formatDate(rate.date)}</td>
            <td>
                <span class="currency-badge">
                    ${escapeHTML(rate.base_currency)}
                </span>
            </td>
            <td>
                <span class="currency-badge">
                    ${escapeHTML(rate.quote_currency)}
                </span>
            </td>
            <td class="rate-value">
                ${formatRate(rate.rate)}
            </td>
            <td>${formatDateTime(rate.updated_at)}</td>
        </tr>
    `).join("");

    elements.resultsCount.textContent =
        `${filteredRates.length} records`;
}

function formatDate(value) {
    const date = new Date(value);

    if (Number.isNaN(date.getTime())) {
        return "Invalid date";
    }

    return date.toLocaleDateString();
}

function formatDateTime(value) {
    if (!value) return "--";

    const date = new Date(value);

    if (Number.isNaN(date.getTime())) {
        return "Invalid date";
    }

    return date.toLocaleString();
}

function formatRate(value) {
    const number = Number(value);

    if (!Number.isFinite(number)) {
        return "--";
    }

    return number.toLocaleString(undefined, {
        minimumFractionDigits: 2,
        maximumFractionDigits: 8
    });
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, char => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    })[char]);
}

function renderEmptyTable(message) {
    elements.tableBody.innerHTML = `
        <tr>
            <td colspan="6" class="empty-state">
                ${escapeHTML(message)}
            </td>
        </tr>
    `;
}

function showError(message) {
    elements.errorMessage.textContent = message;
    elements.errorMessage.classList.remove("hidden");
}

// Events

elements.refreshButton.addEventListener(
    "click",
    loadExchangeRates
);

elements.baseFilter.addEventListener(
    "change",
    loadExchangeRates
);

elements.searchInput.addEventListener(
    "input",
    renderTable
);

elements.sortFilter.addEventListener(
    "change",
    renderTable
);

// Initial load

loadExchangeRates();
