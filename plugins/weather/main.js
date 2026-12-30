// The weather of a city: first its place, then the forecast for it. The script keeps
// nothing in memory between two events; `with` brings back what an answer is for.
const places = "https://geocoding-api.open-meteo.com/v1/search?count=1&name=";
const forecast = "https://api.open-meteo.com/v1/forecast?forecast_days=3&timezone=auto&current=temperature_2m&daily=temperature_2m_min,temperature_2m_max,precipitation_probability_max";

on("open", e => ask(e.settings.city, "show"));
on("settings", e => ask(e.settings.city, "show"));
on("click", e => ask(e.values.city || e.settings.city, "show"));
on("command", e => ask(e.args.city || e.settings.city, e.action));

function ask(city, action) {
  if (action === "show") draw(city, [{kind: "progress", label: "Asking open-meteo.com"}]);
  emit({do: "http", url: places + encodeURIComponent(city), with: {step: "place", city, action}});
}

// agenticc shows the error, at the panel if it was asked for there. A panel drawn beside it would be dropped.
const fail = error => emit({do: "done", error});

on("http.done", e => {
  const asked = e.with;
  if (e.error || e.status !== 200) {
    fail("open-meteo.com gave no weather: " + (e.error || "status " + e.status));
    return;
  }
  let answer;
  try {
    answer = JSON.parse(e.body);
  } catch {
    fail("open-meteo.com gave an unreadable answer");
    return;
  }
  if (asked.step === "place") {
    if (!answer?.results?.length) {
      fail("open-meteo.com knows no city " + asked.city);
      return;
    }
    const {name, latitude, longitude} = answer.results[0] ?? {};
    if (typeof latitude !== "number" || typeof longitude !== "number") {
      fail("open-meteo.com gave an unreadable answer");
      return;
    }
    const unit = e.settings.unit === "°F" ? "&temperature_unit=fahrenheit" : "";
    emit({do: "http", url: forecast + "&latitude=" + latitude + "&longitude=" + longitude + unit, with: {step: "forecast", city: name && typeof name === "string" ? name : asked.city, action: asked.action}});
    return;
  }
  const days = answer?.daily ?? {};
  if (typeof answer?.current?.temperature_2m !== "number" ||
      ![days.time, days.temperature_2m_min, days.temperature_2m_max, days.precipitation_probability_max].every(Array.isArray) ||
      !days.time.every(day => typeof day === "string")) {
    fail("open-meteo.com gave an unreadable answer");
    return;
  }
  const amount = (n, unit) => typeof n === "number" ? Math.round(n) + " " + unit : "—"; // a day may lack one
  const now = amount(answer.current.temperature_2m, e.settings.unit);
  if (asked.action === "insert") {
    emit({do: "composer.insert", text: "It is " + now + " in " + asked.city + "."});
    return;
  }
  draw(asked.city, [
    {kind: "text", text: "**" + now + "** now. From [open-meteo.com](https://open-meteo.com/)."},
    {kind: "table", columns: ["Day", "Low", "High", "Rain"], rows: days.time.map((day, i) =>
      [day, amount(days.temperature_2m_min[i], e.settings.unit), amount(days.temperature_2m_max[i], e.settings.unit), amount(days.precipitation_probability_max[i], "%")])},
  ]);
});

function draw(city, elements) {
  emit({do: "panel", id: "today", title: city, elements: [...elements,
    {kind: "field", id: "city", label: "City", value: city, placeholder: "Name"},
    {kind: "button", id: "show", label: "Show", icon: "refresh", style: "main"}]});
}
