import {useState} from "react";
import {Svc} from "../api";
import type {PflegeFallDTO, PflegeErgebnisDTO, PflegeJahrDTO, PflegeWerteDTO} from "../api";
import {ErrorNotice, Field, Loading, Notice} from "../components/ui";
import {errMsg, eur} from "../lib/format";
import {useBackend} from "../lib/useBackend";

/**
 * Pflegegeld, Verhinderungs- und Kurzzeitpflege nach SGB XI. Gerechnet wird mit
 * den gesetzlichen Beträgen des Jahres; aufgeteilt wird nach dem
 * Versicherungsschutz am Leistungstag.
 */
export default function Pflege() {
    const jahr = new Date().getFullYear();
    const [werteJahr, setWerteJahr] = useState(jahr);
    const werte = useBackend(() => Svc.PflegeWerte(werteJahr), [werteJahr]);
    const jahrStand = useBackend(() => Svc.PflegeJahr(werteJahr), [werteJahr]);
    const stand: PflegeJahrDTO | undefined = jahrStand.data;

    async function aktion(fn: () => Promise<unknown>) {
        setError("");
        try {
            await fn();
            await jahrStand.reload();
        } catch (e) {
            setError(errMsg(e));
        }
    }

    function bearbeiten(f: {id: string; art: string; pflegegrad: number; von: string; bis: string; entgelt: string; aufwand: string; variante: string; minuten: number; ganztag: boolean; person: string}) {
        setEditID(f.id);
        setArt(f.art === "kurzzeit" ? "kurzzeit" : "verhinderung");
        setGrad(String(f.pflegegrad));
        setVon(f.von);
        setBis(f.bis);
        setEntgelt(f.entgelt);
        setAufwand(f.aufwand);
        setVariante(f.variante || "privat");
        setStunden(f.minuten ? String(f.minuten / 60).replace(".", ",") : "");
        setGanztag(f.ganztag);
        setPerson(f.person ?? "");
        setErgebnis(null);
        window.scrollTo({top: 0});
    }

    async function dkvKopieren() {
        setError("");
        setFehlerHinweis("");
        try {
            const text = await Svc.PflegeMonatsText(werteJahr, Number(monat), personFilter) ?? "";
            setDkvText(text);
            // Ohne Zwischenablage bleibt der Text zum Markieren stehen.
            try {
                await navigator.clipboard.writeText(text);
            } catch {
                setFehlerHinweis("Zwischenablage gesperrt – Text bitte markieren und kopieren.");
            }
        } catch (e) {
            setError(errMsg(e));
        }
    }

    async function nachweisDrucken() {
        setError("");
        setNachweis([]);
        try {
            setNachweis((await Svc.PflegeNachweis(werteJahr, Number(monat))) ?? []);
        } catch (e) {
            setError(errMsg(e));
        }
    }

    async function speichern() {
        setBusy(true);
        await aktion(() => Svc.PflegeFallSpeichern({id: editID, art, pflegegrad: Number(grad), von, bis,
            entgelt, aufwand, variante, verbrauchteTage: 0, verbraucht: "", gegen: "", vorlauf,
            minuten: Math.round(Number(stunden.replace(",", ".") || "0") * 60), ganztag, person}));
        setEditID("");
        setBusy(false);
    }

    const [art, setArt] = useState<"verhinderung" | "kurzzeit">("verhinderung");
    const [grad, setGrad] = useState("3");
    const [von, setVon] = useState("");
    const [bis, setBis] = useState("");
    const [entgelt, setEntgelt] = useState("");
    const [aufwand, setAufwand] = useState("");
    const [variante, setVariante] = useState("privat");
    const [stunden, setStunden] = useState("");
    const [ganztag, setGanztag] = useState(false);
    const [person, setPerson] = useState("");
    const [personFilter, setPersonFilter] = useState("");
    const [tage, setTage] = useState("0");
    const [verbraucht, setVerbraucht] = useState("");
    const [gegen, setGegen] = useState("");
    const [vorlauf, setVorlauf] = useState(true);
    const [ergebnis, setErgebnis] = useState<PflegeErgebnisDTO | null>(null);
    const [error, setError] = useState("");
    const [busy, setBusy] = useState(false);
    const [editID, setEditID] = useState("");
    const [teil, setTeil] = useState<Record<string, string>>({});
    const [monat, setMonat] = useState(String(new Date().getMonth() + 1));
    const [nachweis, setNachweis] = useState<string[]>([]);
    const [dkvText, setDkvText] = useState("");
    const [fehlerHinweis, setFehlerHinweis] = useState("");

    async function rechnen() {
        setBusy(true);
        setError("");
        setErgebnis(null);
        try {
            const dto: PflegeFallDTO = {art, pflegegrad: Number(grad), von, bis, entgelt, aufwand, variante,
                verbrauchteTage: Number(tage), verbraucht, gegen, vorlauf,
                minuten: Math.round(Number(stunden.replace(",", ".") || "0") * 60), ganztag, person};
            setErgebnis(await Svc.PflegeRechne(dto));
        } catch (e) {
            setError(errMsg(e));
        } finally {
            setBusy(false);
        }
    }

    const gefiltert = (stand?.faelle ?? []).filter(f => !personFilter || f.person === personFilter);
    const w: PflegeWerteDTO | undefined = werte.data;

    return (
        <div className="page">
            <h1>Pflege</h1>
            <p className="muted">
                Gesetzliche Beträge der sozialen Pflegeversicherung (SGB XI) und ihre Aufteilung nach
                deinem Versicherungsschutz. Ersetzt keinen Bescheid.
            </p>

            <section className="card">
                <h2>Gesetzliche Werte</h2>
                <Field label="Jahr">
                    <select value={werteJahr} onChange={e => setWerteJahr(Number(e.target.value))}>
                        {[2024, 2025, 2026, 2027, 2028].map(j => <option key={j} value={j}>{j}</option>)}
                    </select>
                </Field>
                {werte.error && <ErrorNotice error={werte.error} />}
                {!w && !werte.error && <Loading />}
                {w && (
                    <>
                        <table className="table">
                            <tbody>
                            {Object.entries(w.pflegegeld ?? {}).map(([g, betrag]) => (
                                <tr key={g}><th>Pflegegeld Pflegegrad {g} je Monat</th><td>{eur(betrag)}</td></tr>
                            ))}
                            <tr><th>Gemeinsamer Jahresbetrag (Verhinderungs- und Kurzzeitpflege)</th><td>{eur(w.gemeinsamerJahresbetrag)}</td></tr>
                            <tr><th>Verhinderungspflege je Jahr (eigener Betrag)</th><td>{eur(w.verhinderungMax)}</td></tr>
                            <tr><th>Kurzzeitpflege je Jahr (eigener Betrag)</th><td>{eur(w.kurzzeitMax)}</td></tr>
                            <tr><th>Entlastungsbetrag je Monat</th><td>{eur(w.entlastungsbetrag)}</td></tr>
                            <tr><th>Pflegehilfsmittel je Monat</th><td>{eur(w.pflegehilfsmittel)}</td></tr>
                            <tr><th>Wohnumfeld je Maßnahme</th><td>{eur(w.wohnumfeld)}</td></tr>
                            </tbody>
                        </table>
                        <Notice>Stand {w.ab}. {w.quelle}</Notice>
                        {w.antragNurFolgejahr && <Notice kind="warn">Antrag nur bis zum Ende des Folgejahres möglich (BEEP).</Notice>}
                        {w.sechsMonateVorlauf && <Notice kind="warn">Verhinderungspflege setzt sechs Monate Pflege voraus.</Notice>}
                    </>
                )}
            </section>

            <section className="card">
                <h2>Fall rechnen</h2>
                <div className="grid">
                    <Field label="Art">
                        <select value={art} onChange={e => setArt(e.target.value as "verhinderung" | "kurzzeit")}>
                            <option value="verhinderung">Verhinderungspflege</option>
                            <option value="kurzzeit">Kurzzeitpflege</option>
                        </select>
                    </Field>
                    <Field label="Pflegebedürftige Person" hint="leer = Angabe aus den Einstellungen">
                        <input value={person} onChange={e => setPerson(e.target.value)} />
                    </Field>
                    <Field label="Pflegegrad">
                        <select value={grad} onChange={e => setGrad(e.target.value)}>
                            {[2, 3, 4, 5].map(g => <option key={g} value={g}>{g}</option>)}
                        </select>
                    </Field>
                    <Field label="Von"><input type="date" value={von} onChange={e => setVon(e.target.value)} /></Field>
                    <Field label="Bis"><input type="date" value={bis} onChange={e => setBis(e.target.value)} /></Field>
                    <Field label="Stunden je Tag (stundenweise)">
                        <input value={stunden} onChange={e => setStunden(e.target.value)} placeholder="z. B. 4,5" disabled={ganztag}/>
                    </Field>
                    <Field label="Pflegeentgelt"><input value={entgelt} onChange={e => setEntgelt(e.target.value)} placeholder="0,00" /></Field>
                    <Field label="Notwendige Aufwendungen" hint="Fahrt, Reinigung, Unterkunft – nur mit Nachweis">
                        <input value={aufwand} onChange={e => setAufwand(e.target.value)} placeholder="0,00" />
                    </Field>
                    <Field label="Bereits verbrauchte Tage im Jahr">
                        <input value={tage} onChange={e => setTage(e.target.value)} />
                    </Field>
                    <Field label="Bereits verbrauchter Betrag">
                        <input value={verbraucht} onChange={e => setVerbraucht(e.target.value)} placeholder="0,00" />
                    </Field>
                    <Field label="Verbrauchte Gegenleistung (Kurzzeit bzw. Verhinderung)">
                        <input value={gegen} onChange={e => setGegen(e.target.value)} placeholder="0,00" />
                    </Field>
                </div>
                <h3>Wer ersetzt die Pflege?</h3>
                <p className="muted small">
                    Entgelt und Aufwendungen sind unterschiedlich hoch erstattungsfähig, je nachdem wer pflegt
                    (§ 39 Abs. 2 und 3 SGB XI).
                </p>
                <label className="check">
                    <input type="radio" name="variante" checked={variante === "fremd"} onChange={() => setVariante("fremd")}/>
                    nicht verwandt, verschwägert und nicht im Haushalt – bis zum Jahresbetrag
                </label>
                <label className="check">
                    <input type="radio" name="variante" checked={variante === "erwerb"} onChange={() => setVariante("erwerb")}/>
                    verwandt bis zum zweiten Grad oder im Haushalt, erwerbsmäßig – bis zum Jahresbetrag
                </label>
                <label className="check">
                    <input type="radio" name="variante" checked={variante === "privat"} onChange={() => setVariante("privat")}/>
                    verwandt bis zum zweiten Grad oder im Haushalt, nicht erwerbsmäßig
                </label>
                {variante === "privat" && (
                    <Notice kind="warn">
                        Regelmäßig höchstens das Pflegegeld für zwei Monate (bei Pflegegrad 3: 1.198 €).
                        Notwendige Aufwendungen gehen darüber hinaus, zusammen höchstens bis zum Jahresbetrag.
                        Eine höhere Vergütung ist im Einzelfall begründbar.
                    </Notice>
                )}
                {variante === "erwerb" && (
                    <p className="muted small">
                        Erwerbsmäßig heißt insbesondere: eine andere pflegebedürftige Person in den letzten 12 Monaten
                        mindestens 8 Tage gepflegt – oder die Ersatzpflege länger als 4 Wochen am Stück.
                    </p>
                )}
                <label className="check"><input type="checkbox" checked={ganztag} onChange={e => setGanztag(e.target.checked)}/> ganztägig (Urlaub, Krankheit)</label>
                <label className="check"><input type="checkbox" checked={vorlauf} onChange={e => setVorlauf(e.target.checked)} /> sechs Monate Pflege vorher</label>
                <button className="primary" onClick={rechnen} disabled={busy || !von || !bis}>Rechnen</button>
                <button onClick={speichern} disabled={busy || !von || !bis}>{editID ? "Änderungen speichern" : "Als offenen Fall speichern"}</button>
                {editID && <button className="link" onClick={() => setEditID("")}>Bearbeiten beenden</button>}
                {error && <ErrorNotice error={error} />}
            </section>

            {stand && (
                <section className="card">
                    <h2>Jahr {stand.jahr}</h2>
                    <p>
                        {stand.tage} von 56 Tagen belegt, {stand.restTage} frei · Jahresbetrag {eur(stand.budget)}:
                        abgerechnet {eur(stand.abgerechnet)}, offen {eur(stand.offen)}, Rest {eur(stand.restBudget)}
                    </p>
                    {(stand.hinweise ?? []).map(h => <Notice key={h} kind="warn">{h}</Notice>)}
                    <div className="row">
                        <Field label="Monat">
                            <select value={monat} onChange={e => setMonat(e.target.value)}>
                                {Array.from({length: 12}, (_, i) => <option key={i + 1} value={i + 1}>{i + 1}</option>)}
                            </select>
                        </Field>
                        <Field label="Person">
                            <select value={personFilter} onChange={e => setPersonFilter(e.target.value)}>
                                <option value="">alle</option>
                                {(stand.personen ?? []).map(p => <option key={p} value={p}>{p}</option>)}
                            </select>
                        </Field>
                        <button onClick={nachweisDrucken}>Nachweis 341a (PDF)</button>
                        <button onClick={dkvKopieren}>Für DKV kopieren</button>
                    </div>
                    {fehlerHinweis && <p className="muted small">{fehlerHinweis}</p>}
                    {dkvText && (
                        <pre style={{whiteSpace: "pre-wrap", fontFamily: "monospace", fontSize: 12}}>{dkvText}</pre>
                    )}
                    <p className="muted small">„Für DKV kopieren“ legt Datum, Stunden und Betrag des Monats in die Zwischenablage – für das Formular im Pflegedashboard.</p>
                    {nachweis.length > 0 && (
                        <Notice kind="good">
                            Erzeugt: {nachweis.join(", ")} – im Datenordner unter „nachweise“, zum Unterschreiben und Beilegen zum Beihilfeantrag (LBV 301).
                        </Notice>
                    )}
                    
                    {(gefiltert ?? []).length > 0 && (
                        <table className="table">
                            <thead><tr><th>Zeitraum</th><th>Art</th><th>Kosten</th><th>Erstattung</th><th>Erstattet</th><th>Offen</th><th>Status</th><th/></tr></thead>
                            <tbody>
                            {(gefiltert ?? []).map(f => (
                                <tr key={f.id}>
                                    <td>{f.von} – {f.bis}</td>
                                    <td>{f.art === "kurzzeit" ? "Kurzzeit" : "Verhinderung"}<br/><span className="muted small">{f.variante === "erwerb" ? "Angehörige, erwerbsmäßig" : f.variante === "privat" ? "Angehörige" : "fremd"}</span></td>
                                    <td>{eur(f.kosten)}</td>
                                    <td>{eur(f.erstattung)}</td>
                                    <td>{eur(f.erstattet)}</td>
                                    <td>{eur(f.offen)}</td>
                                    <td>{f.status}</td>
                                    <td>
                                        <button className="link" style={{marginRight: 12}} onClick={() => bearbeiten(f)}>bearbeiten</button>
                                        <input aria-label="erstatteter Betrag" style={{width: 90, marginRight: 4}} placeholder="0,00"
                                               value={teil[f.id] ?? ""} onChange={e => setTeil({...teil, [f.id]: e.target.value})} />
                                        <button className="link" style={{marginRight: 12}}
                                                onClick={() => aktion(() => Svc.PflegeStatusUpdate(f.id, "erstattet", teil[f.id] ?? ""))}>buchen</button>
                                        {f.status === "offen" && <><button className="link" style={{marginRight: 12}} onClick={() => aktion(() => Svc.PflegeStatusUpdate(f.id, "eingereicht", ""))}>einreichen</button>{" "}</>}
                                        {f.status !== "erstattet" && f.status !== "abgelehnt" && <><button className="link" style={{marginRight: 12}} onClick={() => aktion(() => Svc.PflegeStatusUpdate(f.id, "erstattet", ""))}>erstattet</button>{" "}</>}
                                        {!f.status.startsWith("abge") && <><button className="link" style={{marginRight: 12}} onClick={() => aktion(() => Svc.PflegeStatusUpdate(f.id, "abgelehnt", ""))}>ablehnen</button>{" "}</>}
                                        <button className="link" style={{marginRight: 12}} onClick={() => aktion(() => Svc.PflegeFallLoeschen(f.id))}>löschen</button>
                                    </td>
                                </tr>
                            ))}
                            </tbody>
                        </table>
                    )}
                </section>
            )}
            {ergebnis && (
                <section className="card">
                    <h2>Ergebnis</h2>
                    <p>{ergebnis.tage} Tage, {ergebnis.wochen} {ergebnis.wochen === 1 ? "Woche" : "Wochen"} · erstattungsfähig {eur(ergebnis.summe)}</p>
                    {ergebnis.grenze && <p className="muted">Grenze bei Angehörigen, nicht erwerbsmäßig: {eur(ergebnis.grenze)} Pflegeentgelt</p>}
                    <table className="table">
                        <thead><tr><th>Kostenträger</th><th>Anteil</th><th>Betrag</th></tr></thead>
                        <tbody>
                        {(ergebnis.erstattung ?? []).map(t => (
                            <tr key={t.name}><td>{t.name}</td><td>{t.prozent} %</td><td>{eur(t.betrag)}</td></tr>
                        ))}
                        </tbody>
                    </table>
                    <h3>Hälftiges Pflegegeld</h3>
                    <table className="table">
                        <tbody>
                        {(ergebnis.pflegegeld ?? []).map(t => (
                            <tr key={t.name}><td>{t.name}</td><td>{t.prozent} %</td><td>{eur(t.betrag)}</td></tr>
                        ))}
                        </tbody>
                    </table>
                    <ul>{(ergebnis.hinweise ?? []).map(h => <li key={h}>{h}</li>)}</ul>
                </section>
            )}
        </div>
    );
}
