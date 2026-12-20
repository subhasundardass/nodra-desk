import { createFileRoute, Link } from "@tanstack/react-router";

export const Route = createFileRoute("/")({
  component: OverviewPage,
});

function OverviewPage() {
  return (
    <div className="page-stack">
      <section className="page-heading">
        <div>
          <p className="eyebrow">WORKSPACE</p>
          <h1>Overview</h1>
          <p className="page-description">
            Your application workspace, resources and operations in one place.
          </p>
        </div>
      </section>

      <section className="welcome-panel">
        <div className="welcome-copy">
          <span className="welcome-kicker">WELCOME TO NODRA DESK</span>
          <h2>A clear workspace for the way your business works.</h2>
          <p>
            Build around your business resources, documents and workflows. Your
            registered application resources will become available here.
          </p>
        </div>
        <div className="welcome-art" aria-hidden="true">
          <div className="art-window">
            <span />
            <span />
            <span />
            <div className="art-line long" />
            <div className="art-line" />
            <div className="art-grid">
              <i />
              <i />
              <i />
              <i />
            </div>
          </div>
        </div>
      </section>

      <section className="section-block">
        <div className="section-heading">
          <div>
            <p className="eyebrow">GET STARTED</p>
            <h2>Your workspace</h2>
          </div>
        </div>

        <div className="workspace-grid">
          <article className="workspace-tile">
            <span className="tile-icon resource-icon" aria-hidden="true">
              ▦
            </span>
            <h3>Application resources</h3>
            <p>
              DocTypes define the data, fields and behavior used by your
              application.
            </p>
            <Link to="/resources" className="tile-link">
              Browse resources <span aria-hidden="true">→</span>
            </Link>
          </article>

          <article className="workspace-tile">
            <span className="tile-icon document-icon" aria-hidden="true">
              ▤
            </span>
            <h3>Documents</h3>
            <p>
              Work with business records created from your registered
              application resources.
            </p>
            <Link to="/documents" className="tile-link">
              Browse documents <span aria-hidden="true">→</span>
            </Link>
          </article>

          <article className="workspace-tile">
            <span className="tile-icon jobs-icon" aria-hidden="true">
              ⌁
            </span>
            <h3>Background jobs</h3>
            <p>
              Review and create background jobs handled by the application
              runtime.
            </p>
          </article>
        </div>
      </section>

      <section className="next-step-panel">
        <div>
          <p className="eyebrow">NEXT STEP</p>
          <h2>Work with your business documents</h2>
          <p>
            The next frontend layer will connect the resource browser to the
            existing metadata API.
          </p>
        </div>
        <span className="next-step-tag">Frontend foundation</span>
      </section>
    </div>
  );
}
