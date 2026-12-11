import {useState} from "react";
import {Svc} from "../api";
import type {PflegeFallDTO, PflegeErgebnisDTO, PflegeWerteDTO} from "../api";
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

    const [art, setArt] = useState<"verhinderung" | "kurzzeit">("verhinderung");
    const [grad, setGrad] = useState("3");
    const [von, setVon] = useState("");
    const [bis, setBis] = useState("");
    const [kosten, setKosten] = useState("");
    const [angehoerig, setAngehoerig] = useState(true);
    const [erwerb, setErwerb] = useState(false);
    const [tage, setTage] = useState("0");
    const [verbraucht, setVerbraucht] = useState("");
    const [gegen, setGegen] = useState("");
    const [vorlauf, setVorlauf] = useState(true);
    const [ergebnis, setErgebnis] = useState<PflegeErgebnisDTO | null>(null);
    const [error, setError] = useState("");
    const [busy, setBusy] = useState(false);

    async function rechnen() {
        setBusy(true);
        setError("");
        setErgebnis(null);
        try {
            const dto: PflegeFallDTO = {art, pflegegrad: Number(grad), von, bis, kosten,
                angehoerig, erwerbsmaessig: erwerb, verbrauchteTage: Number(tage), verbraucht, gegen, vorlauf};
            setErgebnis(await Svc.PflegeRechne(dto));
        } catch (e) {
            setError(errMsg(e));
        } finally {
            setBusy(false);
        }
    }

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
                    <Field label="Pflegegrad">
                        <select value={grad} onChange={e => setGrad(e.target.value)}>
                            {[2, 3, 4, 5].map(g => <option key={g} value={g}>{g}</option>)}
                        </select>
                    </Field>
                    <Field label="Von"><input type="date" value={von} onChange={e => setVon(e.target.value)} /></Field>
                    <Field label="Bis"><input type="date" value={bis} onChange={e => setBis(e.target.value)} /></Field>
                    <Field label="Kosten"><input value={kosten} onChange={e => setKosten(e.target.value)} placeholder="0,00" /></Field>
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
                <label className="check"><input type="checkbox" checked={angehoerig} onChange={e => setAngehoerig(e.target.checked)} /> Ersatzpflege durch Angehörige oder im Haushalt</label>
                <label className="check"><input type="checkbox" checked={erwerb} onChange={e => setErwerb(e.target.checked)} /> erwerbsmäßig</label>
                <label className="check"><input type="checkbox" checked={vorlauf} onChange={e => setVorlauf(e.target.checked)} /> sechs Monate Pflege vorher</label>
                <button className="primary" onClick={rechnen} disabled={busy || !von || !bis}>Rechnen</button>
                {error && <ErrorNotice error={error} />}
            </section>

            {ergebnis && (
                <section className="card">
                    <h2>Ergebnis</h2>
                    <p>{ergebnis.tage} Tage, {ergebnis.wochen} {ergebnis.wochen === 1 ? "Woche" : "Wochen"} · erstattungsfähig {eur(ergebnis.summe)}</p>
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
