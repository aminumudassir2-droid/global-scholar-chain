import Link from "next/link";
import SupabaseStatus from "@/components/supabase-status";

const pillars = [
  {
    number: "01",
    title: "Verified credentials",
    description:
      "Review the evidence behind a scholar’s qualifications, issuing institutions and verification history.",
  },
  {
    number: "02",
    title: "Learning marketplace",
    description:
      "Give educators tools to offer courses, memberships, books, audio and live learning experiences.",
  },
  {
    number: "03",
    title: "Fair creator earnings",
    description:
      "Make fees and payouts understandable, with clear records for every eligible transaction.",
  },
];

const principles = [
  "Public credential checks are free.",
  "Verification cannot be purchased.",
  "Private documents and bank details stay off-chain.",
  "Every tradition is treated with neutrality and respect.",
];

export default function Home() {
  return (
    <main>
      <div className="announcement">
        <span className="announcement-dot" />
        Building a more transparent global learning ecosystem
      </div>

      <header className="site-header">
        <Link className="brand" href="/" aria-label="Global Scholar Chain home">
          <span className="brand-mark">G</span>
          <span>
            <strong>GLOBAL SCHOLAR</strong>
            <small>CHAIN</small>
          </span>
        </Link>
        <nav className="desktop-nav" aria-label="Main navigation">
          <a href="#mission">Our mission</a>
          <a href="#how-it-works">How it works</a>
          <a href="#principles">Our principles</a>
        </nav>
        <Link className="header-link" href="/auth">
          Sign in / Join GSC <span aria-hidden="true">↗</span>
        </Link>
      </header>

      <section className="hero">
        <div className="hero-copy">
          <div className="eyebrow"><span /> AN OPEN, GLOBAL INITIATIVE</div>
          <h1>Trust in knowledge.<br /><em>Verified across the world.</em></h1>
          <p className="hero-description">
            A neutral platform designed to help people review scholar
            credentials and help educators share knowledge through sustainable
            digital opportunities.
          </p>
          <div className="hero-actions">
            <a className="button button-primary" href="#how-it-works">
              Explore the vision <span aria-hidden="true">→</span>
            </a>
            <Link className="button button-secondary" href="/auth">
              Create your account <span aria-hidden="true">→</span>
            </Link>
          </div>
          <div className="hero-note">
            <span className="note-icon">✳</span>
            Built for every religious tradition. Guided by evidence, privacy and fairness.
          </div>
        </div>

        <div className="hero-art" aria-label="Abstract illustration of a connected global knowledge network">
          <div className="orbit orbit-one" />
          <div className="orbit orbit-two" />
          <div className="orbit orbit-three" />
          <div className="globe">
            <div className="globe-line globe-line-one" />
            <div className="globe-line globe-line-two" />
            <div className="globe-line globe-line-three" />
            <div className="globe-equator" />
            <div className="globe-core">GSC</div>
          </div>
          <span className="node node-one">Knowledge</span>
          <span className="node node-two">Evidence</span>
          <span className="node node-three">Opportunity</span>
          <span className="node node-four">Community</span>
          <div className="art-caption"><span /> CONNECTING KNOWLEDGE, RESPONSIBLY</div>
        </div>
      </section>

      <section className="trust-strip" aria-label="GSC commitments">
        <div><strong>GLOBAL BY DESIGN</strong><span>Made for cross-border collaboration</span></div>
        <div><strong>NEUTRAL BY PRINCIPLE</strong><span>Evidence, not religious judgement</span></div>
        <div><strong>PEOPLE FIRST</strong><span>Privacy and fair opportunity</span></div>
      </section>

      <SupabaseStatus />

      <section className="section mission-section" id="mission">
        <div className="section-heading">
          <div className="eyebrow">WHY GSC EXISTS</div>
          <h2>Recognition should be clear.<br /><em>Opportunity should be fair.</em></h2>
        </div>
        <p className="section-intro">
          Finding trustworthy information about a scholar’s education and
          qualifications can be difficult across borders. At the same time,
          educators need fair ways to share their work and earn from it.
          GSC is being designed to address both challenges.
        </p>
      </section>

      <section className="section pillars-section" id="how-it-works">
        <div className="section-topline">
          <div>
            <div className="eyebrow">THE GSC ECOSYSTEM</div>
            <h2>One platform. Three connected pillars.</h2>
          </div>
          <span className="section-index">01 — 03</span>
        </div>
        <div className="pillar-grid">
          {pillars.map((pillar) => (
            <article className="pillar-card" key={pillar.number}>
              <span className="pillar-number">{pillar.number}</span>
              <div className="pillar-icon" aria-hidden="true">
                {pillar.number === "01" ? "◇" : pillar.number === "02" ? "▤" : "↗"}
              </div>
              <h3>{pillar.title}</h3>
              <p>{pillar.description}</p>
              <span className="card-rule" />
            </article>
          ))}
        </div>
      </section>

      <section className="principles-section" id="principles">
        <div className="principles-copy">
          <div className="eyebrow">OUR NON-NEGOTIABLES</div>
          <h2>Technology must serve <em>people.</em></h2>
          <p>
            GSC will not decide which religion or teaching is true. It will
            focus on verifiable evidence, transparent processes and respectful
            treatment of people from different traditions.
          </p>
        </div>
        <ul className="principle-list">
          {principles.map((principle) => (
            <li key={principle}><span>✓</span>{principle}</li>
          ))}
        </ul>
      </section>

      <section className="closing-section" id="get-involved">
        <div className="closing-orb" aria-hidden="true">G</div>
        <div className="eyebrow">THE FIRST CHAPTER STARTS HERE</div>
        <h2>Build trust. Share knowledge.<br /><em>Empower educators.</em></h2>
        <p>
          GSC is at the foundation stage. We are preparing the technology,
          governance and partnerships needed to build it responsibly.
        </p>
        <a className="button button-light" href="https://github.com/aminumudassir2-droid/global-scholar-chain">
          Follow the open project <span aria-hidden="true">↗</span>
        </a>
      </section>

      <footer className="site-footer">
        <Link className="brand footer-brand" href="/">
          <span className="brand-mark">G</span>
          <span><strong>GLOBAL SCHOLAR</strong><small>CHAIN</small></span>
        </Link>
        <span>Trust in Knowledge. Verified Across the World.</span>
        <span>© {new Date().getFullYear()} GSC — Project in development</span>
      </footer>
    </main>
  );
}
