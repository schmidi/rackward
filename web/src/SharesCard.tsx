// A NAS's shared folders or datasets with what each takes and what is still free (decision 0184).
import type { FolderDTO } from "./api";
import { bytes } from "./HealthPage";
import { t } from "./i18n";

const size = (n?: number) => (n === undefined ? "—" : n === 0 ? "0 B" : bytes(n));

export function SharesCard({ shares }: { shares?: FolderDTO[] }) {
  if (!shares?.length) return null;
  return (
    <section className="card">
      <h3>{t("Shared folders")}</h3>
      <table>
        <thead>
          <tr>
            <th>{t("Name")}</th>
            <th>{t("Volume or pool")}</th>
            <th className="num">{t("Used")}</th>
            <th className="num">{t("Free")}</th>
          </tr>
        </thead>
        <tbody>
          {shares.map((s) => (
            <tr key={`${s.source}|${s.name}`}>
              <td className="mono">{s.name}</td>
              <td className="muted">{s.in}</td>
              <td className="num nowrap">{size(s.used)}</td>
              <td className="num nowrap">{size(s.free)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="muted small">{t("Folders on the same volume or pool share its free space.")}</p>
    </section>
  );
}
