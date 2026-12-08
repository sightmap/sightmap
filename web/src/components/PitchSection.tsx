export default function PitchSection() {
  return (
    <section className="pitch" data-component="PitchSection">
      <div className="container">
        <div className="section-label">The Problem</div>
        <p className="pitch-body">
          Every agent working on your app starts from scratch. It greps source, guesses which components render each screen, points at elements with selectors, and moves on <em>without leaving anything behind</em>.
        </p>
        <p className="pitch-kicker">
          Selectors remain, and they live in one place: the map. A name maps to a selector, so when markup changes you fix one line. Agents write the map and keep it current against the running app.
        </p>
      </div>
    </section>
  )
}
