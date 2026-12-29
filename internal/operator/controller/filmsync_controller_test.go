package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"demo/internal/models"
	syncv1alpha1 "demo/internal/operator/api/v1alpha1"
	"demo/internal/tmdbsync"
)

func TestReconcile_ReessaieApresEchec(t *testing.T) {
	// Faux tmdb-sync : 500 au premier appel, succès ensuite.
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(models.Film{ID: 42, TMDBID: 550, Titre: "Fight Club"})
	}))
	defer server.Close()

	scheme := runtime.NewScheme()
	if err := syncv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("enregistrement du scheme: %v", err)
	}

	fs := &syncv1alpha1.FilmSync{
		// Generation est normalement gérée par l'API server : on la fixe à la main.
		ObjectMeta: metav1.ObjectMeta{Name: "fight-club", Namespace: "default", Generation: 1},
		Spec:       syncv1alpha1.FilmSyncSpec{TMDBID: 550},
	}
	k8sClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(fs).
		WithStatusSubresource(fs).
		Build()

	r := &FilmSyncReconciler{Client: k8sClient, SyncClient: tmdbsync.NewClient(server.URL)}
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(fs)}
	ctx := context.Background()

	assertStatus := func(phase syncv1alpha1.FilmSyncPhase, condition metav1.ConditionStatus) syncv1alpha1.FilmSync {
		t.Helper()
		var got syncv1alpha1.FilmSync
		if err := k8sClient.Get(ctx, req.NamespacedName, &got); err != nil {
			t.Fatalf("lecture FilmSync: %v", err)
		}
		if got.Status.Phase != phase {
			t.Errorf("phase = %q, attendu %q", got.Status.Phase, phase)
		}
		if !meta.IsStatusConditionPresentAndEqual(got.Status.Conditions, syncv1alpha1.ConditionTypeSynced, condition) {
			t.Errorf("condition Synced != %s : %+v", condition, got.Status.Conditions)
		}
		return got
	}

	// 1. Panne : l'erreur doit remonter pour déclencher le requeue.
	_, err := r.Reconcile(ctx, req)
	if err == nil {
		t.Fatal("1er reconcile : erreur attendue")
	}
	if errors.Is(err, reconcile.TerminalError(nil)) {
		t.Error("un 500 doit rester réessayable")
	}
	assertStatus(syncv1alpha1.PhaseFailed, metav1.ConditionFalse)

	// 2. Même génération : la synchro doit être retentée (le bug corrigé).
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatalf("2e reconcile: %v", err)
	}
	got := assertStatus(syncv1alpha1.PhaseSynced, metav1.ConditionTrue)
	if got.Status.FilmID == nil || *got.Status.FilmID != 42 {
		t.Errorf("filmID = %v, attendu 42", got.Status.FilmID)
	}

	// 3. Déjà synchronisé : aucun nouvel appel à tmdb-sync.
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatalf("3e reconcile: %v", err)
	}
	if n := calls.Load(); n != 2 {
		t.Errorf("appels à tmdb-sync = %d, attendu 2", n)
	}
}

func TestReconcile_FilmIntrouvable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	scheme := runtime.NewScheme()
	if err := syncv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("enregistrement du scheme: %v", err)
	}

	fs := &syncv1alpha1.FilmSync{
		ObjectMeta: metav1.ObjectMeta{Name: "inconnu", Namespace: "default", Generation: 1},
		Spec:       syncv1alpha1.FilmSyncSpec{TMDBID: 999999999},
	}
	k8sClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(fs).
		WithStatusSubresource(fs).
		Build()

	r := &FilmSyncReconciler{Client: k8sClient, SyncClient: tmdbsync.NewClient(server.URL)}
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(fs)}
	ctx := context.Background()

	_, err := r.Reconcile(ctx, req)
	if !errors.Is(err, reconcile.TerminalError(nil)) {
		t.Errorf("erreur = %v, attendu une TerminalError", err)
	}
	if !errors.Is(err, tmdbsync.ErrFilmNotFound) {
		t.Errorf("erreur = %v, attendu ErrFilmNotFound", err)
	}

	var got syncv1alpha1.FilmSync
	if err := k8sClient.Get(ctx, req.NamespacedName, &got); err != nil {
		t.Fatalf("lecture FilmSync: %v", err)
	}
	if got.Status.Phase != syncv1alpha1.PhaseFailed {
		t.Errorf("phase = %q, attendu %q", got.Status.Phase, syncv1alpha1.PhaseFailed)
	}
	cond := meta.FindStatusCondition(got.Status.Conditions, syncv1alpha1.ConditionTypeSynced)
	if cond == nil || cond.Status != metav1.ConditionFalse || cond.Reason != "FilmNotFound" {
		t.Errorf("condition Synced = %+v, attendu False/FilmNotFound", cond)
	}
}
