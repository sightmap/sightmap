export default function PitchSection() {
  return (
    <section className="pitch" data-component="PitchSection">
      <div className="container">
        <div className="section-label">The Problem</div>
        <p className="pitch-body">
          Every agent working on your app starts from scratch. When something breaks in production, it greps source, guesses which component is responsible, points at elements with selectors, and moves on <em>without leaving anything behind</em>.
        </p>
        <p className="pitch-kicker">
          A sightmap gives each component a stable identity linked to its source file, so an issue that names the component leads to the code. Selectors remain, in one place: the map. When markup changes you fix one line, and agents keep the map current.
        </p>
      </div>
    </section>
  )
}
