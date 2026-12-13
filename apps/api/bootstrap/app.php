<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Http\Middleware\SandboxTraffic;
use App\Http\Middleware\TrustedIngress;
use App\Sandbox\SandboxError;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\Middleware\TrustProxies;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpKernel\Exception\HttpExceptionInterface;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        api: __DIR__.'/../routes/api.php',
        commands: __DIR__.'/../routes/console.php',
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->web(append: [HandleInertiaRequests::class]);
        $middleware->redirectUsersTo('/admin');
        $middleware->replace(TrustProxies::class, TrustedIngress::class);
        $sandbox = fn (Request $request): bool => $request->is('api/v1/sandbox/*');
        $middleware->trimStrings(except: [$sandbox]);
        $middleware->convertEmptyStringsToNull(except: [$sandbox]);
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->dontReport(SandboxError::class);
        $exceptions->render(function (Throwable $exception, Request $request) {
            if ($request->is('api/v1/sandbox', 'api/v1/sandbox/*')) {
                if ($exception instanceof SandboxError) {
                    return app(SandboxTraffic::class)->failure($exception);
                }

                $status = $exception instanceof HttpExceptionInterface ? $exception->getStatusCode() : 503;
                $reason = match ($status) {
                    404 => 'not_found',
                    405 => 'method_not_allowed',
                    413 => 'request_too_large',
                    default => 'unavailable',
                };

                return app(SandboxTraffic::class)->failure(new SandboxError(
                    $reason, Response::$statusTexts[$status] ?? 'Request failed.', $status,
                    $exception instanceof HttpExceptionInterface ? $exception->getHeaders() : [],
                ));
            }
            if (! $request->is('api', 'api/*')) {
                return null;
            }

            $status = $exception instanceof HttpExceptionInterface ? $exception->getStatusCode() : 500;
            $headers = $exception instanceof HttpExceptionInterface ? $exception->getHeaders() : [];

            return response()->json([
                'error' => ['message' => Response::$statusTexts[$status] ?? 'Request failed.'],
            ], $status, $headers);
        });
        $exceptions->respond(function (Response $response, Throwable $exception, Request $request): Response {
            $status = $response->getStatusCode();
            if (! $request->is('admin', 'admin/*') || ! in_array($status, [403, 404, 500, 503], true)) {
                return $response;
            }

            $errorPage = Inertia::render('admin/Error', ['status' => $status])->toResponse($request)->setStatusCode($status);
            $errorPage->headers->set('Cache-Control', 'private, no-store');

            return $errorPage;
        });
    })->create();
