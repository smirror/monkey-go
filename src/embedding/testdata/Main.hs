{-# LANGUAGE ForeignFunctionInterface #-}
module Main where

import Control.Exception (SomeException, bracket, catch)
import Control.Monad (forM_, unless, when)
import Foreign
import Foreign.C

type Hook = Ptr () -> Int64 -> Ptr Int64 -> IO CInt

foreign import ccall "wrapper" wrap :: Hook -> IO (FunPtr Hook)
foreign import ccall safe "monkey_open" open :: CInt -> IO Word64
foreign import ccall safe "monkey_close" close :: Word64 -> IO CInt
foreign import ccall safe "host_eval" submit :: Word64 -> CString -> CSize -> IO CInt
foreign import ccall safe "host_register" register :: Word64 -> CString -> FunPtr Hook -> IO CInt
foreign import ccall safe "host_call" call :: Word64 -> CString -> Int64 -> Ptr Int64 -> IO CInt

next :: Hook
next _ x out
  | x == maxBound = pure 1
  | otherwise = catch (poke out (x + 1) >> pure 0) failed
  where
    failed :: SomeException -> IO CInt
    failed _ = pure 1

check :: IO CInt -> IO ()
check action = do
  status <- action
  unless (status == 0) (fail ("monkey status " ++ show status))

invoke :: Word64 -> String -> Int64 -> IO Int64
invoke h name arg = withCString name $ \key -> alloca $ \out -> do
  check (call h key arg out)
  peek out

acquire :: CInt -> IO Word64
acquire engine = do
  h <- open engine
  when (h == 0) (fail "open")
  pure h

main :: IO ()
main = do
  src <- readFile "host.mk"
  forM_ [1,2] $ \engine -> bracket (wrap next) freeHaskellFunPtr $ \fn ->
    bracket (acquire engine) (check . close) $ \h -> do
      withCString "next" $ \name -> check (register h name fn)
      withCStringLen src $ \(buf,len) -> check (submit h buf (fromIntegral len))
      answers <- mapM (invoke h "step") [40,40,maxBound]
      bounds <- mapM (invoke h "identity") [minBound,maxBound]
      unless (answers == [42,43,3] && bounds == [minBound,maxBound]) (fail "unexpected result")
      edges <- mapM (invoke h "checkedNext") [minBound,maxBound - 1,maxBound]
      unless (edges == [minBound + 1,maxBound,0]) (fail "callback limits")
      putStrLn ("Haskell " ++ show engine ++ " " ++ show answers ++ " + i64 bounds")
