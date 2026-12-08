export default function PitchSection() {
  return (
    <section className="pitch" data-component="PitchSection">
      <div className="container">
        <div className="section-label">The Problem</div>
        <p className="pitch-body">
          Every agent working on your app starts from scratch. It greps source, guesses what each screen and component is, points at elements with selectors, and moves on <em>without leaving anything behind</em>.
        </p>
        <p className="pitch-kicker">
          A sightmap gives each component a stable identity and notes on how it behaves, so the next agent starts with context. Selectors remain, in one place: the map. When markup changes you fix one line, and agents keep the map current.
        </p>
      </div>
    </section>
  )
}
