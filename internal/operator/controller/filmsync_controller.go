package controller

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	syncv1alpha1 "demo/internal/operator/api/v1alpha1"
	"demo/internal/tmdbsync"
)

// FilmSyncReconciler réconcilie l'état réel (film synchronisé en DB) avec l'état
// désiré décrit par une ressource FilmSync.
type FilmSyncReconciler struct {
	client.Client
	SyncClient *tmdbsync.Client
}

func (r *FilmSyncReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var fs syncv1alpha1.FilmSync
	if err := r.Get(ctx, req.NamespacedName, &fs); err != nil {
		// La ressource a été supprimée entre-temps : rien à faire (pas de finalizer en v1).
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Rien à refaire si ce spec a déjà été synchronisé avec succès.
	// Un échec (PhaseFailed) doit repasser ici, sinon le requeue ne sert à rien.
	if fs.Status.ObservedGeneration == fs.Generation && fs.Status.Phase == syncv1alpha1.PhaseSynced {
		return ctrl.Result{}, nil
	}

	film, err := r.SyncClient.Sync(fs.Spec.TMDBID)
	if err != nil {
		fs.Status.Phase = syncv1alpha1.PhaseFailed
		fs.Status.ObservedGeneration = fs.Generation
		meta.SetStatusCondition(&fs.Status.Conditions, metav1.Condition{
			Type:               syncv1alpha1.ConditionTypeSynced,
			Status:             metav1.ConditionFalse,
			Reason:             "SyncFailed",
			Message:            err.Error(),
			ObservedGeneration: fs.Generation,
		})
		if statusErr := r.Status().Update(ctx, &fs); statusErr != nil {
			logger.Error(statusErr, "échec de la mise à jour du status après un échec de sync")
		}
		// Erreur retournée => controller-runtime requeue automatiquement avec backoff exponentiel.
		return ctrl.Result{}, fmt.Errorf("sync film tmdb_id=%d: %w", fs.Spec.TMDBID, err)
	}

	fs.Status.Phase = syncv1alpha1.PhaseSynced
	fs.Status.FilmID = &film.ID
	fs.Status.Titre = film.Titre
	fs.Status.ObservedGeneration = fs.Generation
	meta.SetStatusCondition(&fs.Status.Conditions, metav1.Condition{
		Type:               syncv1alpha1.ConditionTypeSynced,
		Status:             metav1.ConditionTrue,
		Reason:             "SyncSucceeded",
		Message:            fmt.Sprintf("film %q synchronisé (id=%d)", film.Titre, film.ID),
		ObservedGeneration: fs.Generation,
	})

	if err := r.Status().Update(ctx, &fs); err != nil {
		return ctrl.Result{}, fmt.Errorf("mise à jour status: %w", err)
	}

	logger.Info("film synchronisé", "tmdbID", fs.Spec.TMDBID, "filmID", film.ID)
	return ctrl.Result{}, nil
}

func (r *FilmSyncReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		// Ignore les événements dus à nos propres écritures de status, qui court-circuiteraient le backoff.
		For(&syncv1alpha1.FilmSync{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Complete(r)
}
